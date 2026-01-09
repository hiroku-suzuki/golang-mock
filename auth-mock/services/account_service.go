package services

import (
	"context"
	"errors"

	"auth-mock/apperrors"
	"auth-mock/models"
	"auth-mock/repositories"
)

// 既存の AuthService と同様に Basic 認証を使うので、
// parseBasicAuth は auth_service.go にあるものを再利用する前提です。
// （別ファイルなら共通化してもOK）

type AccountService struct {
	clientRepo  repositories.ClientRepository
	accountRepo repositories.AccountRepository
}

func NewAccountService(
	clientRepo repositories.ClientRepository,
	accountRepo repositories.AccountRepository,
) *AccountService {
	return &AccountService{
		clientRepo:  clientRepo,
		accountRepo: accountRepo,
	}
}

// GET /authapi/account/:id のビジネスロジック
func (s *AccountService) GetAccountByID(
	ctx context.Context,
	authHeader string,
	id string,
) (*models.Account, error) {

	// 1. RP認証（Basic 認証）
	clientID, clientSecret, err := parseBasicAuth(authHeader)
	if err != nil {
		return nil, apperrors.New(apperrors.ErrorInvalidClient, "client authentication failed")
	}

	client, err := s.clientRepo.FindByID(ctx, clientID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.New(apperrors.ErrorInvalidClient, "client not found")
		}
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to load client")
	}

	if client.Secret != clientSecret {
		return nil, apperrors.New(apperrors.ErrorInvalidClient, "invalid client secret")
	}

	// 2. パラメータバリデーション
	if id == "" {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "id is required")
	}

	// 3. アカウント検索
	account, err := s.accountRepo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.New(apperrors.ErrorNotFound, "account not found")
		}
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to load account")
	}

	return account, nil
}
