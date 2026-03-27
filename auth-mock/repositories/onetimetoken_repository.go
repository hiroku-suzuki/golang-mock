package repositories

import (
	"context"
	"sync"

	"auth-mock/models"
)

type OneTimeTokenRepository interface {
	Save(ctx context.Context, t *models.OneTimeToken) error
	Find(ctx context.Context, tokenValue string) (*models.OneTimeToken, error)
	MarkUsed(ctx context.Context, tokenValue string) error
}

type MemoryOneTimeTokenRepository struct {
	mu    sync.RWMutex
	store map[string]models.OneTimeToken
}

func NewMemoryOneTimeTokenRepository() OneTimeTokenRepository {
	return &MemoryOneTimeTokenRepository{
		store: make(map[string]models.OneTimeToken),
	}
}

func (r *MemoryOneTimeTokenRepository) Save(ctx context.Context, t *models.OneTimeToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[t.Token] = *t
	return nil
}

func (r *MemoryOneTimeTokenRepository) Find(ctx context.Context, tokenValue string) (*models.OneTimeToken, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.store[tokenValue]
	if !ok {
		return nil, ErrNotFound
	}
	return &t, nil
}

func (r *MemoryOneTimeTokenRepository) MarkUsed(ctx context.Context, tokenValue string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.store[tokenValue]
	if !ok {
		return ErrNotFound
	}
	t.Used = true
	r.store[tokenValue] = t
	return nil
}
