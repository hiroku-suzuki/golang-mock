package repositories

import (
	"context"

	"auth-mock/models"
)

// データが見つからなかったときに返す共通エラー

type NotFoundError struct{}

func (e *NotFoundError) Error() string { return "not found" }

var ErrNotFound = &NotFoundError{}

// クライアント情報取得インターフェース

type ClientRepository interface {
	FindByID(ctx context.Context, id string) (*models.Client, error)
}

// ユーザ情報取得インターフェース

type UserRepository interface {
	FindByID(ctx context.Context, id string) (*models.User, error)
}
