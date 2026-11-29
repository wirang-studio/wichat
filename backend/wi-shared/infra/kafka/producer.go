package kafka

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/segmentio/kafka-go"
	"github.com/wichat/wichat/backend/wi-shared/infra/logger"
)

// Producer publishes bytes to a Kafka topic.
type Producer interface {
	Publish(ctx context.Context, topic string, key, value []byte) error
	Close() error
}

type producer struct {
	writer *kafka.Writer
	log    logger.Logger
}

// NewProducer returns a Producer. Empty brokers yields a nil Producer and no error.
// Auth/TLS misconfiguration (unpaired credentials, unsupported mechanism)
// fails fast, before the empty-brokers check.
func NewProducer(cfg Config, log logger.Logger) (Producer, error) {
	if err := cfg.validateBasic(); err != nil {
		return nil, err
	}
	if len(cfg.Brokers) == 0 {
		return nil, nil
	}

	w := &kafka.Writer{
		Addr:         kafka.TCP(cfg.Brokers...),
		Balancer:     &kafka.Hash{},
		BatchTimeout: 10 * time.Millisecond,
		WriteTimeout: 5 * time.Second,
		RequiredAcks: kafka.RequireAll,
		Async:        false,
	}
	if d := cfg.dialer(); d != nil {
		w.Transport = &kafka.Transport{
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				return d.DialContext(ctx, network, address)
			},
		}
	}
	return producer{writer: w, log: log}, nil
}

func (p producer) Publish(ctx context.Context, topic string, key, value []byte) error {
	topic = strings.TrimSpace(topic)
	if topic == "" {
		return fmt.Errorf("kafka: topic required")
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	err := p.writer.WriteMessages(ctx, kafka.Message{
		Topic: topic,
		Key:   key,
		Value: value,
	})
	if err != nil {
		p.log.Error("kafka publish", "topic", topic, "err", err)
		return err
	}

	return nil
}

func (p producer) Close() error {
	return p.writer.Close()
}
