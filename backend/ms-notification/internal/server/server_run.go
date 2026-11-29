package server

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	generalgrpc "github.com/wichat/wichat/backend/ms-notification/internal/general/delivery/grpc"
	notifygrpc "github.com/wichat/wichat/backend/ms-notification/internal/notify/delivery/grpc"
	"github.com/wichat/wichat/backend/ms-notification/internal/notify/service"
	"github.com/wichat/wichat/backend/ms-notification/pkg/mail"
	notificationv1 "github.com/wichat/wichat/backend/wi-shared/models/gen/notification/v1"
)

const serveShutdownTimeout = 5 * time.Second

func (s *server) Run(ctx context.Context) error {
	if err := s.cfg.Validate(); err != nil {
		return err
	}

	// Mail
	var mailSender mail.Sender
	if s.cfg.Env == "development" && strings.TrimSpace(s.cfg.SMTPUser) == "" {
		mailSender = mail.NewLogSender(s.log)
	} else {
		sender, err := mail.NewSender(s.cfg)
		if err != nil {
			return fmt.Errorf("mail: %w", err)
		}
		mailSender = sender
	}

	// Notify
	notifySvc := service.NewService(mailSender, s.log, s.cfg.Env == "development")

	// gRPC
	addr := s.cfg.ListenAddr()
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}

	// Health probe: ms-notification has no hard upstream dependency at
	// serve time (SMTP is only dialled per send), so the probe is built
	// with a nil check and reports SERVING once the process is up. The
	// standard grpc health service and General.Health both report it.
	grpcSrv, probe := newGRPCServer(ctx, s.log, s.cfg.InternalGrpcToken, nil)
	notificationv1.RegisterNotifyServiceServer(grpcSrv, notifygrpc.NewServer(notifySvc))
	notificationv1.RegisterGeneralServiceServer(grpcSrv, generalgrpc.NewServer("ms-notification", probe.servingStatus))

	// Listen
	errCh := make(chan error, 1)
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
