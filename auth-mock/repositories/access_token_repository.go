package repositories

import (
	"context"
	"sync"

	"auth-mock/models"
)

var _ AccessTokenRepository = (*MemoryAccessTokenRepository)(nil)

// アクセストークン保存・取得
type AccessTokenRepository interface {
	Save(ctx context.Context, t *models.AccessToken) error
	Find(ctx context.Context, tokenValue string) (*models.AccessToken, error)
}

// インメモリ実装
type MemoryAccessTokenRepository struct {
	mu    sync.RWMutex
	store map[string]models.AccessToken
}

func NewMemoryAccessTokenRepository() AccessTokenRepository {
	return &MemoryAccessTokenRepository{
		store: make(map[string]models.AccessToken),
	}
}

func (r *MemoryAccessTokenRepository) Save(ctx context.Context, t *models.AccessToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[t.Value] = *t
	return nil
}

func (r *MemoryAccessTokenRepository) Find(ctx context.Context, tokenValue string) (*models.AccessToken, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.store[tokenValue]
	if !ok {
		return nil, ErrNotFound
	}
	// 期限切れチェックは service 側でやるのでここではそのまま返す
	return &t, nil
}
