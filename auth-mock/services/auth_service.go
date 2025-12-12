package services

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"example.com/auth-mock/apperrors"
	"example.com/auth-mock/models"
	"example.com/auth-mock/repositories"
)

type AuthService struct {
	userRepo   repositories.UserRepository
	clientRepo repositories.ClientRepository
}

func NewAuthService(userRepo repositories.UserRepository, clientRepo repositories.ClientRepository) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		clientRepo: clientRepo,
	}
}

// Authorization: Basic base64(client_id:client_secret)

func parseBasicAuth(authHeader string) (clientID, clientSecret string, err error) {
	if authHeader == "" {
		return "", "", errors.New("missing authorization header")
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Basic") {
		return "", "", errors.New("invalid authorization header")
	}

	decoded, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", "", errors.New("invalid base64")
	}

	creds := strings.SplitN(string(decoded), ":", 2)
	if len(creds) != 2 {
		return "", "", errors.New("invalid basic auth format")
	}

	return creds[0], creds[1], nil
}

// 認証処理のメイン

func (s *AuthService) Authenticate(ctx context.Context, authHeader string, req models.AuthenticateRequest) (*models.AuthenticateResult, error) {
	// 1. RP 認証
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

	// 2. リクエストのバリデーション
	if req.UserID == "" || req.AuthenticationType == "" {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "user_id and authentication_type are required")
	}

	if req.AuthenticationType != "password" {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "authentication_type must be 'password'")
	}

	if req.Password == "" {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "password is required for password authentication")
	}

	if req.Scope != "" && !strings.Contains(req.Scope, "openid") {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "scope must contain 'openid' when specified")
	}

	// 3. ユーザ認証
	user, err := s.userRepo.FindByID(ctx, req.UserID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.New(apperrors.ErrorInvalidGrant, "invalid user_id or password")
		}
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to load user")
	}

	if user.Password != req.Password {
		return nil, apperrors.New(apperrors.ErrorInvalidGrant, "invalid user_id or password")
	}

	// 4. トークン生成
	accessToken, err := generateRandomToken(32)
	if err != nil {
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to generate access token")
	}

	refreshToken, err := generateRandomToken(32)
	if err != nil {
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to generate refresh token")
	}

	idToken, err := generateIDToken(user, client, time.Hour)
	if err != nil {
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to generate id token")
	}

	return &models.AuthenticateResult{
		Code:         "success",
		AccessToken:  accessToken,
		TokenType:    "bearer",
		ExpiresIn:    3600,
		RefreshToken: refreshToken,
		IDToken:      idToken,
	}, nil
}
