package kafka

import (
	"errors"
	"testing"

	"github.com/Aifyel/petCryptoCurrency/internal/entities"
)

func TestNewConsumerValidatesConfiguration(t *testing.T) {
	tests := []struct {
		name    string
		brokers []string
		groupID string
	}{
		{name: "empty broker list", groupID: "test-group"},
		{name: "empty group id", brokers: []string{"localhost:9092"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			consumer, err := NewConsumer(tt.brokers, tt.groupID)
			if !errors.Is(err, entities.ErrInvalidParams) {
				t.Fatalf("NewConsumer() error = %v, want ErrInvalidParams", err)
			}
			if consumer != nil {
				t.Fatalf("NewConsumer() consumer = %#v, want nil", consumer)
			}
		})
	}
}

func TestNewConsumerCreatesReader(t *testing.T) {
	consumer, err := NewConsumer([]string{"localhost:9092"}, "test-group")
	if err != nil {
		t.Fatalf("NewConsumer() error = %v", err)
	}
	if consumer == nil {
		t.Fatal("NewConsumer() returned a nil reader")
	}
	if err := consumer.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}
