package repositories

import (
	"context"

	"auth-mock/models"
)

// ----------/authapi/auth/authenticate----------

// クライアント用インメモリ実装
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

// ----------/authapi/account/:id----------
type MemoryAccountRepository struct{}

func NewMemoryAccountRepository() AccountRepository {
	return &MemoryAccountRepository{}
}

func (r *MemoryAccountRepository) FindByID(ctx context.Context, id string) (*models.Account, error) {
	if acc, ok := mockAccounts[id]; ok {
		// 値コピーなのでポインタで返す
		return &acc, nil
	}
	return nil, ErrNotFound
}
