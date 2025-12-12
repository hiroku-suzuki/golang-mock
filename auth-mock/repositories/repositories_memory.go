package repositories

import (
	"context"
	"errors"

	"example.com/auth-mock/models"
)

// リポジトリ層から返すエラーを識別するための簡易エラー

var ErrNotFound = errors.New("target data not found")

// メモリ上の ClientRepository 実装

type MemoryClientRepository struct{}

func NewMemoryClientRepository() *MemoryClientRepository {
	return &MemoryClientRepository{}
}

func (r *MemoryClientRepository) FindByID(ctx context.Context, id string) (*models.Client, error) {
	c, ok := mockClients[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &c, nil
}

// メモリ上の UserRepository 実装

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
