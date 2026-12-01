package testSupport

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	authrepo "github.com/wichat/wichat/backend/ms-user/internal/auth/repository"
	authmock "github.com/wichat/wichat/backend/ms-user/internal/auth/repository/mock"
	"github.com/wichat/wichat/backend/ms-user/internal/auth/service"
	categorymock "github.com/wichat/wichat/backend/ms-user/internal/channel-category/repository/mock"
	channelmock "github.com/wichat/wichat/backend/ms-user/internal/channel/repository/mock"
	channelservice "github.com/wichat/wichat/backend/ms-user/internal/channel/service"
	groupmembermock "github.com/wichat/wichat/backend/ms-user/internal/group-member/repository/mock"
	grouprolemock "github.com/wichat/wichat/backend/ms-user/internal/group-role/repository/mock"
	grouprepo "github.com/wichat/wichat/backend/ms-user/internal/group/repository"
	groupmock "github.com/wichat/wichat/backend/ms-user/internal/group/repository/mock"
	groupservice "github.com/wichat/wichat/backend/ms-user/internal/group/service"
	"github.com/wichat/wichat/backend/ms-user/internal/models"
	userrepo "github.com/wichat/wichat/backend/ms-user/internal/user/repository"
	usermock "github.com/wichat/wichat/backend/ms-user/internal/user/repository/mock"
	userservice "github.com/wichat/wichat/backend/ms-user/internal/user/service"
	"github.com/wichat/wichat/backend/ms-user/pkg/mfa"
	googleoauth "github.com/wichat/wichat/backend/ms-user/pkg/oauth"
	"github.com/wichat/wichat/backend/ms-user/pkg/username"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
	notificationv1 "github.com/wichat/wichat/backend/wi-shared/models/gen/notification/v1"
)

const TestJWTSecret = "test-secret-must-be-32-characters!!"

// FakeNotifier records outbound notification sends in tests.
type FakeNotifier struct {
	Sends    int
	LastCode string
}

func (f *FakeNotifier) Send(_ context.Context, in *notificationv1.SendRequest) (*notificationv1.SendResponse, error) {
	f.Sends++
	if in != nil && in.Vars != nil {
		f.LastCode = in.Vars["code"]
	}

	return &notificationv1.SendResponse{Ok: true}, nil
}

// TestRepos returns in-memory Postgres repository mocks sharing state.
func TestRepos(st *usermock.State) (userrepo.PgRepository, grouprepo.PgRepository, authrepo.SessionRepository) {
	return usermock.NewPgRepositoryMock(st), groupmock.NewPgRepositoryMock(st), authmock.NewPgRepositoryMock(st)
}

// RedisClient starts miniredis and returns a go-redis client tied to test cleanup.
func RedisClient(t *testing.T) *redis.Client {
	t.Helper()
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mr.Close)

	return redis.NewClient(&redis.Options{Addr: mr.Addr()})
}

// NewAuthService wires auth, user, and group services with a shared miniredis OTP backend.
// The returned Miniredis handle supports FastForward in rate-limit tests.
// Optional bools: mfaEnabled (defaults to true when omitted).
func NewAuthService(t *testing.T, st *usermock.State, now func() time.Time, mfaEnabled ...bool) (service.Service, *FakeNotifier, userrepo.PgRepository, userservice.Service, groupservice.Service, *miniredis.Miniredis) {
	t.Helper()

	users, groups, sessions := TestRepos(st)
	notify := &FakeNotifier{}

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(mr.Close)

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	log := logger.New(logger.Options{Service: "auth-test", Env: "test", Level: "error"})
	members := groupmembermock.NewPgRepositoryMock(st)
	roles := grouprolemock.NewPgRepositoryMock(st)
	emailAuth := authrepo.NewRedisEmailAuthStore(rdb)
	mfaKey := mfa.DeriveEncryptionKey(TestJWTSecret)
	wa, err := mfa.NewWebAuthn("http://localhost:8080", "localhost", "http://localhost:8080", "WiChat")
	if err != nil {
		t.Fatal(err)
	}
	refresh := authrepo.NewRedisRefreshStore(rdb)
	mfaEnabledFlag := true
	if len(mfaEnabled) > 0 {
		mfaEnabledFlag = mfaEnabled[0]
	}
	userSvc := userservice.NewServiceWithMFA(users, groups, members, nil, sessions, refresh, emailAuth, userrepo.NewRedisEmailChangeStore(rdb), userrepo.NewMFAEnrollmentStore(rdb), wa, mfaKey, notify, []byte(TestJWTSecret), log).
		WithMFAEnabled(mfaEnabledFlag)
	channelSvc := channelservice.NewService(channelmock.NewPgRepositoryMock(st), categorymock.NewPgRepositoryMock(st), groups, members, roles, sessions, []byte(TestJWTSecret), log)
	groupSvc := groupservice.NewService(groups, members, roles, channelSvc, users, disabledGroupMinio(log), sessions, []byte(TestJWTSecret), log)
	opts := &service.Options{
		Now:      now,
		MFA:      authrepo.NewMFAStore(rdb),
		WebAuthn: wa,
		MFAKey:   mfaKey,
	}
	mfaEn := mfaEnabledFlag
	opts.MFAEnabled = &mfaEn
	svc, err := service.NewService(users, sessions, refresh, []byte(TestJWTSecret), log, googleoauth.Config{}, authrepo.NewRedisPasswordResetStore(rdb), emailAuth, notify, userSvc, opts)
	if err != nil {
		t.Fatal(err)
	}

	return svc, notify, users, userSvc, groupSvc, mr
}

// RegisterSession completes register + email OTP in tests.
func RegisterSession(t *testing.T, svc service.Service, notify *FakeNotifier, in models.RegisterInput) *models.SessionResult {
	t.Helper()
	ctx := context.Background()

	if in.Username == "" {
		handle, err := username.BaseFromEmail(in.Email)
		if err != nil {
			t.Fatal(err)
		}
		in.Username = handle
	}

	step, err := svc.Register(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if step.Challenge == nil {
		t.Fatal("expected email challenge")
	}
	code := notify.LastCode
	if code == "" {
		t.Fatal("expected emailed code")
	}

	sess, err := svc.VerifyRegister(ctx, step.Challenge.ChallengeID, code)
	if err != nil {
		t.Fatal(err)
	}

	return sess
}

// LoginSession completes login + email OTP in tests.
func LoginSession(t *testing.T, svc service.Service, notify *FakeNotifier, in models.LoginInput) *models.SessionResult {
	t.Helper()
	ctx := context.Background()

	step, err := svc.Login(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	if step.Challenge == nil {
		t.Fatal("expected email challenge")
	}
	code := notify.LastCode
	if code == "" {
		t.Fatal("expected emailed code")
	}

	sess, err := svc.VerifyLogin(ctx, step.Challenge.ChallengeID, code)
	if err != nil {
		t.Fatal(err)
	}

	return sess
}
