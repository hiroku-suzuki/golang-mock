package repositories

import (
	"context"

	"example.com/auth-mock/models"
)

// クライアント情報取得
// モック用とDB用を抽象化するためにインターフェース化

type ClientRepository interface {
	FindByID(ctx context.Context, id string) (*models.Client, error)
}

// ユーザ情報取得
// モック用とDB用を抽象化するためにインターフェース化
type UserRepository interface {
	FindByID(ctx context.Context, id string) (*models.User, error)
}
