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
		// The Transport must dial with a RAW net.Dialer. kafka.Dialer.DialContext
		// returns a *kafka.Conn, not a plain TCP connection: its Read/Write speak
		// fetch/produce batches, not raw Kafka protocol frames. Wrapping it as
		// the Transport's Dial made every ApiVersions/Metadata/Produce frame
		// arrive at the broker as garbage, surfacing as the misleading
		// "[3] Unknown Topic Or Partition" on every publish (the topic, broker
		// and credentials were never the problem). The Transport performs the
		// SASL/TLS handshake itself via Transport.SASL/TLS after ApiVersions,
		// exactly like kafka-go's own NewWriter does — so pass the mechanism
		// and TLS config through, and never a kafka.Dialer, here.
		w.Transport = &kafka.Transport{
			Dial: (&net.Dialer{Timeout: 10 * time.Second}).DialContext,
			SASL: d.SASLMechanism,
			TLS:  d.TLS,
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

// WriterTransport returns the RoundTripper configured on a Producer created by NewProducer.
func WriterTransport(p Producer) kafka.RoundTripper {
	pr, ok := p.(producer)
	if !ok {
		return nil
	}
	return pr.writer.Transport
}
