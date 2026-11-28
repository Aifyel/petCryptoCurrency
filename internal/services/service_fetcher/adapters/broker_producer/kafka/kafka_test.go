package kafka

import (
	"context"
	"errors"
	"testing"

	"github.com/Aifyel/petCryptoCurrency/internal/entities"
	"github.com/Aifyel/petCryptoCurrency/internal/services/service_fetcher/usecase"
)

func TestNewProducerRequiresBrokers(t *testing.T) {
	producer, err := NewProducer(nil, nil)
	if !errors.Is(err, entities.ErrInvalidParams) {
		t.Fatalf("NewProducer() error = %v, want ErrInvalidParams", err)
	}
	if producer != nil {
		t.Fatalf("NewProducer() producer = %#v, want nil", producer)
	}
}

func TestProducerRejectsUnknownTopic(t *testing.T) {
	producer := &Producer{}
	err := producer.Produce(context.Background(), nil, usecase.Topic("unknown"))
	if !errors.Is(err, entities.ErrInvalidParams) {
		t.Fatalf("Produce() error = %v, want ErrInvalidParams", err)
	}
}
