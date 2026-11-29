package kafka

import (
	"testing"

	"github.com/segmentio/kafka-go"
)

func TestNewProducerEmptyBrokers(t *testing.T) {
	t.Parallel()

	p, err := NewProducer(Config{}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if p != nil {
		t.Fatal("NewProducer with empty brokers = non-nil, want nil")
	}
}

func TestNewProducerRejectsUnpairedCredentials(t *testing.T) {
	t.Parallel()

	for _, cfg := range []Config{
		{Brokers: []string{"broker:9092"}, Username: "user"},
		{Brokers: []string{"broker:9092"}, Password: "pass"},
		{Username: "user"},
	} {
		if _, err := NewProducer(cfg, testLogger()); err == nil {
			t.Fatalf("NewProducer(%+v) = nil error, want pairing error", cfg)
		}
	}
}

func TestNewProducerRejectsUnsupportedMechanism(t *testing.T) {
	t.Parallel()

	cfg := Config{Brokers: []string{"broker:9092"}, Username: "user", Password: "pass", SASLMechanism: "scram-sha-256"}
	if _, err := NewProducer(cfg, testLogger()); err == nil {
		t.Fatal("NewProducer with scram mechanism = nil error, want error")
	}
}

func TestNewProducerPlainKeepsDefaultTransport(t *testing.T) {
	t.Parallel()

	p, err := NewProducer(Config{Brokers: []string{"broker:9092"}}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if p == nil {
		t.Fatal("NewProducer = nil, want a producer")
	}
	pr, ok := p.(producer)
	if !ok {
		t.Fatalf("NewProducer = %T, want producer", p)
	}
	if pr.writer.Transport != nil {
		t.Fatalf("writer.Transport = %v, want nil (default transport) for plain config", pr.writer.Transport)
	}
}

func TestNewProducerWithAuthWiresTransport(t *testing.T) {
	t.Parallel()

	p, err := NewProducer(Config{Brokers: []string{"broker:9092"}, Username: "user", Password: "pass"}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	pr, ok := p.(producer)
	if !ok {
		t.Fatalf("NewProducer = %T, want producer", p)
	}
	transport, ok := pr.writer.Transport.(*kafka.Transport)
	if !ok {
		t.Fatalf("writer.Transport = %T, want *kafka.Transport", pr.writer.Transport)
	}
	if transport.Dial == nil {
		t.Fatal("writer.Transport.Dial = nil, want the SASL dialer wired in")
	}
}

func TestNewProducerWithTLSOnlyWiresTransport(t *testing.T) {
	t.Parallel()

	p, err := NewProducer(Config{Brokers: []string{"broker:9093"}, TLSEnabled: true}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	pr, ok := p.(producer)
	if !ok {
		t.Fatalf("NewProducer = %T, want producer", p)
	}
	if pr.writer.Transport == nil {
		t.Fatal("writer.Transport = nil, want a transport for TLSEnabled")
	}
}
