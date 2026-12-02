package kafka_test

import (
	"net"
	"testing"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
	wikafka "github.com/wichat/wichat/backend/wi-shared/infra/kafka"
)

func TestNewProducerEmptyBrokers(t *testing.T) {
	t.Parallel()

	p, err := wikafka.NewProducer(wikafka.Config{}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if p != nil {
		t.Fatal("NewProducer with empty brokers = non-nil, want nil")
	}
}

func TestNewProducerRejectsUnpairedCredentials(t *testing.T) {
	t.Parallel()

	for _, cfg := range []wikafka.Config{
		{Brokers: []string{"broker:9092"}, Username: "user"},
		{Brokers: []string{"broker:9092"}, Password: "pass"},
		{Username: "user"},
	} {
		if _, err := wikafka.NewProducer(cfg, testLogger()); err == nil {
			t.Fatalf("wikafka.NewProducer(%+v) = nil error, want pairing error", cfg)
		}
	}
}

func TestNewProducerRejectsUnsupportedMechanism(t *testing.T) {
	t.Parallel()

	cfg := wikafka.Config{Brokers: []string{"broker:9092"}, Username: "user", Password: "pass", SASLMechanism: "scram-sha-256"}
	if _, err := wikafka.NewProducer(cfg, testLogger()); err == nil {
		t.Fatal("NewProducer with scram mechanism = nil error, want error")
	}
}

func TestNewProducerPlainKeepsDefaultTransport(t *testing.T) {
	t.Parallel()

	p, err := wikafka.NewProducer(wikafka.Config{Brokers: []string{"broker:9092"}}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if p == nil {
		t.Fatal("NewProducer = nil, want a producer")
	}
	if wikafka.WriterTransport(p) != nil {
		t.Fatalf("writer.Transport = %v, want nil (default transport) for plain config", wikafka.WriterTransport(p))
	}
}

func TestNewProducerWithAuthWiresTransport(t *testing.T) {
	t.Parallel()

	p, err := wikafka.NewProducer(wikafka.Config{Brokers: []string{"broker:9092"}, Username: "user", Password: "pass"}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	wt := wikafka.WriterTransport(p)
	transport, ok := wt.(*kafka.Transport)
	if !ok {
		t.Fatalf("writer.Transport = %T, want *kafka.Transport", wt)
	}
	if transport.Dial == nil {
		t.Fatal("writer.Transport.Dial = nil, want a dial function")
	}
	// The SASL mechanism must be wired on the Transport itself, not hidden
	// inside a kafka.Dialer: the Transport runs authenticateSASL after
	// ApiVersions. It must carry the configured credentials.
	mechanism, ok := transport.SASL.(plain.Mechanism)
	if !ok {
		t.Fatalf("writer.Transport.SASL = %T, want plain.Mechanism", transport.SASL)
	}
	if mechanism.Username != "user" {
		t.Fatalf("writer.Transport.SASL username = %q, want %q", mechanism.Username, "user")
	}
	// Dial must return a RAW tcp connection, never a *kafka.Conn: a
	// *kafka.Conn's Read/Write speak fetch/produce batches, not raw Kafka
	// protocol frames, so the Transport cannot speak through one.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		_ = c.Close()
	}()
	conn, err := transport.Dial(t.Context(), "tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, isKafkaConn := conn.(*kafka.Conn); isKafkaConn {
		t.Fatal("writer.Transport.Dial returned a *kafka.Conn, want a raw *net.TCPConn")
	}
	if _, isTCPConn := conn.(*net.TCPConn); !isTCPConn {
		t.Fatalf("writer.Transport.Dial returned %T, want *net.TCPConn", conn)
	}
}

func TestNewProducerWithTLSOnlyWiresTransport(t *testing.T) {
	t.Parallel()

	p, err := wikafka.NewProducer(wikafka.Config{Brokers: []string{"broker:9093"}, TLSEnabled: true}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if wikafka.WriterTransport(p) == nil {
		t.Fatal("writer.Transport = nil, want a transport for TLSEnabled")
	}
	wt := wikafka.WriterTransport(p)
	transport, ok := wt.(*kafka.Transport)
	if !ok {
		t.Fatalf("writer.Transport = %T, want *kafka.Transport", wt)
	}
	if transport.TLS == nil {
		t.Fatal("writer.Transport.TLS = nil, want the TLS config wired in")
	}
	if transport.SASL != nil {
		t.Fatalf("writer.Transport.SASL = %v, want nil when no credentials are set", transport.SASL)
	}
}
