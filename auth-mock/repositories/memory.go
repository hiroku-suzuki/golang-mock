package repositories

import (
	"context"

	"auth-mock/models"
)

// クライアント用インメモリ実装

type MemoryClientRepository struct{}

func NewMemoryClientRepository() *MemoryClientRepository {
	return &MemoryClientRepository{}
}

func (r *MemoryClientRepository) FindByID(ctx context.Context, id string) (*models.Client, error) {
	c, ok := mockdata.mockClients[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &c, nil
}

// ユーザ用インメモリ実装

type MemoryUserRepository struct{}

func NewMemoryUserRepository() *MemoryUserRepository {
	return &MemoryUserRepository{}
}

func (r *MemoryUserRepository) FindByID(ctx context.Context, id string) (*models.User, error) {
	u, ok := mockUsers[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &u, nil
}
