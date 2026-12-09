// Package cache holds short-lived lookups shared by request handlers. With
// REDIS_URL set it uses Redis so every backend instance sees the same values;
// otherwise it keeps them in memory.
package cache

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/tuyensinhcap123/backend/internal/domain/entity"
	"github.com/tuyensinhcap123/backend/internal/repository"
)

// DefaultStatusTTL bounds how long a lock can take to apply on an instance
// that did not perform it.
const DefaultStatusTTL = 30 * time.Second

const statusDeleted = "deleted"

// Store is a string key/value store with expiry.
type Store interface {
	Get(ctx context.Context, key string) (string, bool, error)
	Set(ctx context.Context, key, value string, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

// NewRedisStore connects to Redis at url (redis://host:port/db).
func NewRedisStore(ctx context.Context, url string) (Store, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(options)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}
	return &redisStore{client: client}, nil
}

type redisStore struct {
	client *redis.Client
}

func (s *redisStore) Get(ctx context.Context, key string) (string, bool, error) {
	value, err := s.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value, true, nil
}

func (s *redisStore) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	return s.client.Set(ctx, key, value, ttl).Err()
}

func (s *redisStore) Delete(ctx context.Context, key string) error {
	return s.client.Del(ctx, key).Err()
}

// NewMemoryStore keeps values in this process only.
func NewMemoryStore() Store {
	return &memoryStore{values: map[string]memoryValue{}, now: time.Now}
}

type memoryValue struct {
	value     string
	expiresAt time.Time
}

type memoryStore struct {
	mu     sync.Mutex
	values map[string]memoryValue
	now    func() time.Time
}

func (s *memoryStore) Get(_ context.Context, key string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.values[key]
	if !ok || !s.now().Before(entry.expiresAt) {
		delete(s.values, key)
		return "", false, nil
	}
	return entry.value, true, nil
}

func (s *memoryStore) Set(_ context.Context, key, value string, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.values[key] = memoryValue{value: value, expiresAt: s.now().Add(ttl)}
	return nil
}

func (s *memoryStore) Delete(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.values, key)
	return nil
}

// AccountStatusLookup reads an account's status.
type AccountStatusLookup interface {
	GetByID(ctx context.Context, id uuid.UUID) (*entity.Account, error)
}

// AccountStatusGuard answers "is this account still allowed in?" for every
// authenticated request, caching the status for a short time.
type AccountStatusGuard struct {
	store    Store
	accounts AccountStatusLookup
	ttl      time.Duration
}

func NewAccountStatusGuard(store Store, accounts AccountStatusLookup, ttl time.Duration) *AccountStatusGuard {
	if ttl <= 0 {
		ttl = DefaultStatusTTL
	}
	return &AccountStatusGuard{store: store, accounts: accounts, ttl: ttl}
}

func statusKey(accountID uuid.UUID) string {
	return "account_status:" + accountID.String()
}

// IsActive reports whether the account exists and is active (or pending).
func (g *AccountStatusGuard) IsActive(ctx context.Context, accountID uuid.UUID) (bool, error) {
	status, found, err := g.store.Get(ctx, statusKey(accountID))
	if err != nil {
		// A cache outage must not lock everybody out: read the database.
		log.Printf("Account status cache unavailable: %v", err)
		found = false
	}
	if !found {
		account, err := g.accounts.GetByID(ctx, accountID)
		switch {
		case errors.Is(err, repository.ErrAccountNotFound):
			status = statusDeleted
		case err != nil:
			return false, err
		default:
			status = account.Status
		}
		if err := g.store.Set(ctx, statusKey(accountID), status, g.ttl); err != nil {
			log.Printf("Unable to cache account status: %v", err)
		}
	}
	return status == entity.AccountStatusActive || status == "pending", nil
}

// Invalidate drops the cached status so a lock or unlock applies immediately.
func (g *AccountStatusGuard) Invalidate(ctx context.Context, accountID uuid.UUID) {
	if err := g.store.Delete(ctx, statusKey(accountID)); err != nil {
		log.Printf("Unable to invalidate account status cache: %v", err)
	}
}
