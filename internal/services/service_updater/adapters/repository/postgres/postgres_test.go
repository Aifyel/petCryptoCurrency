package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/Aifyel/petCryptoCurrency/internal/entities"
)

func TestNewRepositoryRequiresConnectionString(t *testing.T) {
	repo, err := NewRepository(context.Background(), "", nil)
	if !errors.Is(err, entities.ErrInvalidParams) {
		t.Fatalf("NewRepository() error = %v, want ErrInvalidParams", err)
	}
	if repo != nil {
		t.Fatalf("NewRepository() repository = %#v, want nil", repo)
	}
}
