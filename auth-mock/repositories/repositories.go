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

// アクセストークンの保存・取得インターフェース
// Authenticate 成功時に Save し、/auth/token/verify で Find する。

type AccessTokenRepository interface {
	Save(ctx context.Context, t *models.AccessToken) error
	Find(ctx context.Context, tokenValue string) (*models.AccessToken, error)
}
