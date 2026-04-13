package repositories

import (
	"context"
	"sync"

	"auth-mock/models"
)

type RefreshTokenRepository interface {
	Save(ctx context.Context, t *models.RefreshToken) error
	Find(ctx context.Context, tokenValue string) (*models.RefreshToken, error)
	Delete(ctx context.Context, tokenValue string) error
}

type MemoryRefreshTokenRepository struct {
	mu    sync.RWMutex
	store map[string]models.RefreshToken
}

func NewMemoryRefreshTokenRepository() RefreshTokenRepository {
	return &MemoryRefreshTokenRepository{
		store: make(map[string]models.RefreshToken),
	}
}

func (r *MemoryRefreshTokenRepository) Save(ctx context.Context, t *models.RefreshToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[t.Value] = *t
	return nil
}

func (r *MemoryRefreshTokenRepository) Find(ctx context.Context, tokenValue string) (*models.RefreshToken, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	t, ok := r.store[tokenValue]
	if !ok {
		return nil, ErrNotFound
	}
	return &t, nil
}

func (r *MemoryRefreshTokenRepository) Delete(ctx context.Context, tokenValue string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.store, tokenValue)
	return nil
}
