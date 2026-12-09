package cache

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

type accountsStub struct {
	status map[uuid.UUID]string
	reads  int
	err    error
}

func (a *accountsStub) GetByID(_ context.Context, id uuid.UUID) (*entity.Account, error) {
	a.reads++
	if a.err != nil {
		return nil, a.err
	}
	status, ok := a.status[id]
	if !ok {
		return nil, repository.ErrAccountNotFound
	}
	return &entity.Account{ID: id, Status: status}, nil
}

type failingStore struct{}

func (failingStore) Get(context.Context, string) (string, bool, error) {
	return "", false, errors.New("redis down")
}
func (failingStore) Set(context.Context, string, string, time.Duration) error {
	return errors.New("redis down")
}
func (failingStore) Delete(context.Context, string) error { return errors.New("redis down") }

func TestGuardCachesStatusAndHonoursInvalidation(t *testing.T) {
	id := uuid.New()
	accounts := &accountsStub{status: map[uuid.UUID]string{id: "active"}}
	guard := NewAccountStatusGuard(NewMemoryStore(), accounts, time.Minute)

	for i := 0; i < 3; i++ {
		if active, err := guard.IsActive(context.Background(), id); err != nil || !active {
			t.Fatalf("IsActive = %v, %v", active, err)
		}
	}
	if accounts.reads != 1 {
		t.Fatalf("database reads = %d, want 1 (cached)", accounts.reads)
	}

	accounts.status[id] = "locked"
	guard.Invalidate(context.Background(), id)
	if active, _ := guard.IsActive(context.Background(), id); active {
		t.Fatal("locked account still active after invalidation")
	}
	if active, _ := guard.IsActive(context.Background(), uuid.New()); active {
		t.Fatal("unknown account treated as active")
	}
}

func TestGuardFallsBackToDatabaseWhenCacheFails(t *testing.T) {
	id := uuid.New()
	accounts := &accountsStub{status: map[uuid.UUID]string{id: "active"}}
	guard := NewAccountStatusGuard(failingStore{}, accounts, time.Minute)
	if active, err := guard.IsActive(context.Background(), id); err != nil || !active {
		t.Fatalf("IsActive = %v, %v; want database fallback", active, err)
	}

	accounts.err = errors.New("database down")
	if _, err := guard.IsActive(context.Background(), id); err == nil {
		t.Fatal("database failure was not reported")
	}
}

func TestMemoryStoreExpires(t *testing.T) {
	store := NewMemoryStore().(*memoryStore)
	now := time.Now()
	store.now = func() time.Time { return now }
	_ = store.Set(context.Background(), "k", "v", time.Second)
	if value, ok, _ := store.Get(context.Background(), "k"); !ok || value != "v" {
		t.Fatal("fresh value missing")
	}
	now = now.Add(2 * time.Second)
	if _, ok, _ := store.Get(context.Background(), "k"); ok {
		t.Fatal("expired value returned")
	}
}
