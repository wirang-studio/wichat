package server

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	generalgrpc "github.com/wichat/wichat/backend/ms-chat/internal/general/delivery/grpc"
	mentionrepo "github.com/wichat/wichat/backend/ms-chat/internal/mention/repository"
	mentionservice "github.com/wichat/wichat/backend/ms-chat/internal/mention/service"
	messagegrpc "github.com/wichat/wichat/backend/ms-chat/internal/message/delivery/grpc"
	messagerepo "github.com/wichat/wichat/backend/ms-chat/internal/message/repository"
	messageservice "github.com/wichat/wichat/backend/ms-chat/internal/message/service"
	outboxrepo "github.com/wichat/wichat/backend/ms-chat/internal/outbox/repository"
	outboxservice "github.com/wichat/wichat/backend/ms-chat/internal/outbox/service"
	searchindexservice "github.com/wichat/wichat/backend/ms-chat/internal/search-index/service"
	searchgrpc "github.com/wichat/wichat/backend/ms-chat/internal/search/delivery/grpc"
	searchkafka "github.com/wichat/wichat/backend/ms-chat/internal/search/delivery/kafka"
	searchrepo "github.com/wichat/wichat/backend/ms-chat/internal/search/repository"
	searchservice "github.com/wichat/wichat/backend/ms-chat/internal/search/service"
	wicrypto "github.com/wichat/wichat/backend/wi-shared/crypto"
	"github.com/wichat/wichat/backend/wi-shared/infra/elasticsearch"
	wikafka "github.com/wichat/wichat/backend/wi-shared/infra/kafka"
	"github.com/wichat/wichat/backend/wi-shared/infra/minio"
	"github.com/wichat/wichat/backend/wi-shared/microservices"
	msUser "github.com/wichat/wichat/backend/wi-shared/microservices/services/ms-user"
	"github.com/wichat/wichat/backend/wi-shared/microservices/utils"
	msgrpc "github.com/wichat/wichat/backend/wi-shared/microservices/utils/grpc"
	chatv1 "github.com/wichat/wichat/backend/wi-shared/models/gen/chat/v1"
	userv1 "github.com/wichat/wichat/backend/wi-shared/models/gen/user/v1"
)

const serveShutdownTimeout = 5 * time.Second

func (s *server) Run(ctx context.Context) error {
	if err := s.cfg.Validate(); err != nil {
		return err
	}

	// Database
	if strings.TrimSpace(s.cfg.DatabaseURL) == "" {
		return errors.New("DATABASE_URL is required")
	}

	sqldb, err := sql.Open("pgx", s.cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	sqldb.SetMaxOpenConns(25)
	sqldb.SetMaxIdleConns(10)
	sqldb.SetConnMaxLifetime(30 * time.Minute)
	sqldb.SetConnMaxIdleTime(5 * time.Minute)
	defer func() { _ = sqldb.Close() }()

	if err := sqldb.PingContext(ctx); err != nil {
		return fmt.Errorf("postgres ping: %w", err)
	}

	db := bun.NewDB(sqldb, pgdialect.New())
	defer func() { _ = db.Close() }()

	// User service
	if strings.TrimSpace(s.cfg.MSUserHost) == "" {
		return errors.New("MS_USER_HOST is required")
	}

	userConn, err := msgrpc.Dial(s.cfg.MSUserHost, msgrpc.DialOptions{
		Insecure:      true,
		InternalToken: s.cfg.InternalGrpcToken,
	})
	if err != nil {
		return fmt.Errorf("ms-user dial: %w", err)
	}
	defer func() { _ = userConn.Close() }()

	userGRPC := msUser.NewGRPC(userConn, utils.DefaultSettings, s.log)

	// Kafka (outbox producer + search-index consumer share one config:
	// SASL/TLS from KAFKA_* env via Config.KafkaConfig; Validate already
	// failed closed on unpaired credentials / skip-verify outside dev).
	kafkaBrokers := wikafka.ParseBrokers(s.cfg.KafkaBrokers)
	if len(kafkaBrokers) == 0 {
		return errors.New("KAFKA_BROKERS is required")
	}
	topic := strings.TrimSpace(s.cfg.KafkaChatEventsTopic)
	if topic == "" {
		return errors.New("KAFKA_CHAT_EVENTS_TOPIC is required")
	}

	kafkaProducer, err := wikafka.NewProducer(s.cfg.KafkaConfig(), s.log)
	if err != nil {
		return fmt.Errorf("kafka producer: %w", err)
	}
	if kafkaProducer == nil {
		return errors.New("kafka producer: unavailable")
	}
	defer func() { _ = kafkaProducer.Close() }()

	// Elasticsearch indexer (search query API/UI deferred; index stays wired).
	// Auth/TLS from ELASTICSEARCH_* env via Config.ElasticsearchConfig;
	// Validate already failed closed on unpaired credentials, an unknown
	// backend, or skip-verify outside dev. The indexer proves the
	// credentials live at startup: its first EnsureIndex call is an
	// authenticated request, and a 401 there is logged + retried, not silent.
	esURL := strings.TrimSpace(s.cfg.ElasticsearchURL)
	if esURL == "" {
		return errors.New("ELASTICSEARCH_URL is required")
	}
	esIndex := strings.TrimSpace(s.cfg.ElasticsearchMessagesIdx)
	if esIndex == "" {
		return errors.New("ELASTICSEARCH_MESSAGES_INDEX is required")
	}

	esClient, err := elasticsearch.New(s.cfg.ElasticsearchConfig(), s.log)
	if err != nil {
		return fmt.Errorf("elasticsearch: %w", err)
	}

	groupID := strings.TrimSpace(s.cfg.KafkaConsumerGroup)
	if groupID == "" {
		return errors.New("KAFKA_CONSUMER_GROUP is required")
	}

	consumerCfg := s.cfg.KafkaConfig()
	consumerCfg.StartOffset = wikafka.FirstOffset
	kafkaConsumer, err := wikafka.NewConsumer(consumerCfg, s.log)
	if err != nil {
		return fmt.Errorf("kafka consumer: %w", err)
	}
	defer func() { _ = kafkaConsumer.Close() }()

	// MinIO (channel attachments; empty endpoint disables uploads)
	minioClient, err := minio.New(s.cfg.MinioConfig(), s.log)
	if err != nil {
		return fmt.Errorf("minio: %w", err)
	}

	// Services
	var msgKeyring *wicrypto.Keyring
	if krCfg, ok, krErr := wicrypto.LoadConfigFromEnv("WICHAT"); krErr != nil {
		return fmt.Errorf("message crypto config: %w", krErr)
	} else if ok {
		msgKeyring, err = wicrypto.NewKeyring(krCfg)
		if err != nil {
			return fmt.Errorf("message keyring: %w", err)
		}
	}
	outboxPg := outboxrepo.NewPgRepository(db, s.log)
	messagePg := messagerepo.NewPgRepositoryWithKeyring(db, outboxPg, s.log, msgKeyring)
	messageMinio := messagerepo.NewMinioRepositoryWithKeyring(minioClient, msgKeyring)
	outboxSvc := outboxservice.NewService(outboxPg, kafkaProducer, topic, s.log)
	esRepo := searchrepo.NewEsRepository(esClient)
	searchPgRepo := searchrepo.NewPgRepositoryWithKeyring(db, s.log, msgKeyring)
	searchIndexSvc := searchindexservice.NewService(esRepo, s.log)
	mentionPg := mentionrepo.NewPgRepository(db, s.log)
	mentionSvc := mentionservice.NewService(mentionPg, userGRPC.Channel, userGRPC.Auth, s.log)
	searchQuerySvc := searchservice.NewQueryServiceWithFallback(esRepo, searchPgRepo, userGRPC.Channel, s.log)
	searchIndexer := searchkafka.NewSearchIndexer(kafkaConsumer, searchIndexSvc, s.log)
	messageSvc := messageservice.NewService(messagePg, mentionPg, messageMinio, userGRPC.Auth, userGRPC.Channel, userGRPC.GroupRole, outboxPg, s.log)
	go func() {
		ticker := time.NewTicker(time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if deleted, gcErr := messageSvc.CleanupOrphanAttachments(ctx, 24*time.Hour, 100); gcErr != nil {
					s.log.Error("orphan attachment gc failed", "err", gcErr)
				} else if deleted > 0 {
					s.log.Info("orphan attachment gc completed", "deleted", deleted)
				}
			}
		}
	}()

	// Health probe: Postgres + ms-user reachability, re-checked every 10s.
	// The standard grpc health service and General.Health both report it.
	healthCheck := func(probeCtx context.Context) error {
		if err := sqldb.PingContext(probeCtx); err != nil {
			return fmt.Errorf("postgres ping: %w", err)
		}
		if _, err := userGRPC.General.Health(probeCtx, &userv1.HealthRequest{}); err != nil {
			return fmt.Errorf("ms-user health: %w", err)
		}
		return nil
	}

	// gRPC
	addr := s.cfg.ListenAddr()
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}

	grpcSrv, probe := newGRPCServer(ctx, s.log, s.cfg.InternalGrpcToken, healthCheck)
	chatv1.RegisterMessageServiceServer(grpcSrv, messagegrpc.NewServer(messageSvc))
	chatv1.RegisterSearchServiceServer(grpcSrv, searchgrpc.NewServer(searchQuerySvc, mentionSvc))
	chatv1.RegisterGeneralServiceServer(grpcSrv, generalgrpc.NewServer("ms-chat", probe.servingStatus))

	// Listen
	go microservices.NewHealthMonitor(s.log, microservices.HealthTarget{
		Name: "ms-user",
		Conn: userConn,
		Check: func(probeCtx context.Context) error {
			_, hErr := userGRPC.General.Health(probeCtx, &userv1.HealthRequest{})
			return hErr
		},
	}).Run(ctx)

	errCh := make(chan error, 1)
	go func() {
		delay := 2 * time.Second
		const maxDelay = 10 * time.Second
		for {
			err := searchIndexer.Run(ctx)
			if err == nil || ctx.Err() != nil {
				return
			}
			s.log.Warn("search indexer stopped; retrying", "err", err, "retry_in", delay.String())
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			delay *= 2
			if delay > maxDelay {
				delay = maxDelay
			}
		}
	}()

	go func() {
		delay := 2 * time.Second
		const maxDelay = 10 * time.Second
		for {
			err := outboxSvc.RunRelay(ctx)
			if err == nil || ctx.Err() != nil {
				return
			}
			s.log.Warn("outbox relay stopped; retrying", "err", err, "retry_in", delay.String())
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			delay *= 2
			if delay > maxDelay {
				delay = maxDelay
			}
		}
	}()

	go func() {
		s.log.Info("listening", "addr", addr)
		if err := grpcSrv.Serve(lis); err != nil {
			errCh <- fmt.Errorf("serve: %w", err)
		}
	}()

	// Shutdown
	shutdown := func() {
		stopped := make(chan struct{})
		go func() {
			grpcSrv.GracefulStop()
			close(stopped)
		}()
		select {
		case <-stopped:
		case <-time.After(serveShutdownTimeout):
			grpcSrv.Stop()
		}
	}

	// Wait
	select {
	case <-ctx.Done():
		shutdown()
		return nil
	case err := <-errCh:
		shutdown()
		return err
	}
}
