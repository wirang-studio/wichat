package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	kafkaconsumers "github.com/wichat/wichat/backend/api-gateway/internal/kafka/consumers"
	"github.com/wichat/wichat/backend/api-gateway/internal/realtime/hub"
	wikafka "github.com/wichat/wichat/backend/wi-shared/infra/kafka"
	wiminio "github.com/wichat/wichat/backend/wi-shared/infra/minio"
	"github.com/wichat/wichat/backend/wi-shared/microservices"
)

const httpShutdownTimeout = 5 * time.Second

func (s *server) Run(ctx context.Context) error {
	if err := s.cfg.Validate(); err != nil {
		return err
	}

	// User service
	ms, err := microservices.Open(microservices.Config{
		Log:               s.log,
		Settings:          s.cfg.Microservices,
		UserAddr:          s.cfg.UserHost,
		ChatAddr:          s.cfg.ChatHost,
		NotificationAddr:  s.cfg.NotificationHost,
		InternalGrpcToken: s.cfg.InternalGrpcToken,
	})
	if err != nil {
		return err
	}
	defer func() { _ = ms.Close() }()

	// Kafka (realtime fanout). SASL/TLS come from cfg.KafkaConfig(); the
	// consumer was plain-TCP before, so without KAFKA_USERNAME/PASSWORD
	// it cannot read from the production SASL broker.
	kafkaCfg := s.cfg.KafkaConfig()
	if len(kafkaCfg.Brokers) == 0 {
		return errors.New("KAFKA_BROKERS is required")
	}
	if kafkaCfg.Topic == "" {
		return errors.New("KAFKA_CHAT_EVENTS_TOPIC is required")
	}

	kafkaConsumer, err := wikafka.NewConsumer(kafkaCfg, s.log)
	if err != nil {
		return fmt.Errorf("kafka consumer: %w", err)
	}
	defer func() { _ = kafkaConsumer.Close() }()

	kafkaProducer, err := wikafka.NewProducer(kafkaCfg, s.log)
	if err != nil {
		return fmt.Errorf("kafka producer: %w", err)
	}
	if kafkaProducer != nil {
		defer func() { _ = kafkaProducer.Close() }()
	}

	// MinIO (files proxy). Empty MINIO_ENDPOINT yields a disabled client
	// and the proxy answers 503; no bucket bootstrap here — the bucket
	// policy is owned by ms-user (EnsurePublicReadBucket).
	minioClient, err := wiminio.New(s.cfg.MinioConfig(), s.log)
	if err != nil {
		return fmt.Errorf("minio: %w", err)
	}

	// Realtime hub
	rtHub := hub.New()
	broadcaster := newKafkaBroadcaster(kafkaProducer, kafkaCfg.Topic, rtHub)
	fanout := kafkaconsumers.NewRealtimeFanout(kafkaConsumer, rtHub, s.log)
	monitor := ms.StartHealthMonitor(ctx, s.log)

	// Handler
	handler, err := s.buildHandler(ms, rtHub, broadcaster, monitor, minioClient)
	if err != nil {
		return err
	}

	// HTTP server
	httpSrv := &http.Server{
		Addr:              s.cfg.HTTPListenAddr(),
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// Listen
	errCh := make(chan error, 1)
	go func() {
		runWithBackoff(ctx, s.log, "realtime fanout", fanout.Run)
	}()

	go func() {
		s.log.Info("http listening", "addr", s.cfg.HTTPListenAddr(), "kafka_group", s.cfg.RealtimeKafkaGroupID())
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http serve: %w", err)
		}
	}()

	// Shutdown
	shutdown := func() {
		stopCtx, cancel := context.WithTimeout(context.Background(), httpShutdownTimeout)
		defer cancel()
		_ = httpSrv.Shutdown(stopCtx)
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

func runWithBackoff(ctx context.Context, log interface{ Warn(string, ...any) }, name string, fn func(context.Context) error) {
	delay := 2 * time.Second
	const maxDelay = 10 * time.Second
	for {
		err := fn(ctx)
		if err == nil || ctx.Err() != nil {
			return
		}
		if log != nil {
			log.Warn(name+" stopped; retrying", "err", err, "retry_in", delay.String())
		}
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
}
