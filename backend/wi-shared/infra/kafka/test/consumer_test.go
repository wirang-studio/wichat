package kafka_test

import (
	"testing"

	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
	wikafka "github.com/wichat/wichat/backend/wi-shared/infra/kafka"
)

func TestNewConsumerEmptyBrokers(t *testing.T) {
	t.Parallel()

	c, err := wikafka.NewConsumer(wikafka.Config{Topic: "chat-events", GroupID: "g1"}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if c != nil {
		t.Fatal("NewConsumer with empty brokers = non-nil, want nil")
	}
}

func TestNewConsumerRejectsUnpairedCredentials(t *testing.T) {
	t.Parallel()

	cfg := wikafka.Config{Brokers: []string{"broker:9092"}, Topic: "chat-events", GroupID: "g1", Username: "user"}
	if _, err := wikafka.NewConsumer(cfg, testLogger()); err == nil {
		t.Fatal("NewConsumer with username but no password = nil error, want error")
	}
}

func TestNewConsumerRejectsUnsupportedMechanism(t *testing.T) {
	t.Parallel()

	cfg := wikafka.Config{Brokers: []string{"broker:9092"}, Topic: "chat-events", GroupID: "g1", Username: "user", Password: "pass", SASLMechanism: "oauthbearer"}
	if _, err := wikafka.NewConsumer(cfg, testLogger()); err == nil {
		t.Fatal("NewConsumer with oauthbearer mechanism = nil error, want error")
	}
}

func TestNewConsumerRequiresTopicAndGroupID(t *testing.T) {
	t.Parallel()

	base := wikafka.Config{Brokers: []string{"broker:9092"}, Topic: "chat-events", GroupID: "g1"}
	if _, err := wikafka.NewConsumer(wikafka.Config{Brokers: base.Brokers, GroupID: base.GroupID}, testLogger()); err == nil {
		t.Fatal("NewConsumer without topic = nil error, want error")
	}
	if _, err := wikafka.NewConsumer(wikafka.Config{Brokers: base.Brokers, Topic: base.Topic}, testLogger()); err == nil {
		t.Fatal("NewConsumer without group id = nil error, want error")
	}
}

func TestNewConsumerPlainUsesDefaultDialer(t *testing.T) {
	t.Parallel()

	c, err := wikafka.NewConsumer(wikafka.Config{Brokers: []string{"broker:9092"}, Topic: "chat-events", GroupID: "g1"}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	if wikafka.ReaderDialer(c) != kafka.DefaultDialer {
		t.Fatal("reader dialer is not kafka.DefaultDialer for plain config")
	}
}

func TestNewConsumerWithAuthWiresDialer(t *testing.T) {
	t.Parallel()

	c, err := wikafka.NewConsumer(wikafka.Config{
		Brokers:  []string{"broker:9092"},
		Topic:    "chat-events",
		GroupID:  "g1",
		Username: "user",
		Password: "pass",
	}, testLogger())
	if err != nil {
		t.Fatal(err)
	}
	d := wikafka.ReaderDialer(c)
	if d == nil {
		t.Fatal("reader dialer = nil, want the SASL dialer wired in")
	}
	mech, ok := d.SASLMechanism.(plain.Mechanism)
	if !ok {
		t.Fatalf("SASLMechanism = %T, want plain.Mechanism", d.SASLMechanism)
	}
	if mech.Username != "user" || mech.Password != "pass" {
		t.Fatalf("SASLMechanism = %+v, want user/pass", mech)
	}
	if d.TLS != nil {
		t.Fatalf("TLS = %v, want nil without TLSEnabled", d.TLS)
	}
}
