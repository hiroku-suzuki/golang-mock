package services

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"auth-mock/apperrors"
	"auth-mock/models"
	"auth-mock/repositories"
)

const oneTimeTokenTTL = 300 // 秒

type OneTimeTokenService struct {
	clientRepo   repositories.ClientRepository
	userRepo     repositories.UserRepository
	tokenRepo    repositories.AccessTokenRepository
	ottRepo      repositories.OneTimeTokenRepository
	refreshRepo  repositories.RefreshTokenRepository
}

func NewOneTimeTokenService(
	clientRepo repositories.ClientRepository,
	userRepo repositories.UserRepository,
	tokenRepo repositories.AccessTokenRepository,
	ottRepo repositories.OneTimeTokenRepository,
	refreshRepo repositories.RefreshTokenRepository,
) *OneTimeTokenService {
	return &OneTimeTokenService{
		clientRepo:   clientRepo,
		userRepo:     userRepo,
		tokenRepo:    tokenRepo,
		ottRepo:      ottRepo,
		refreshRepo:  refreshRepo,
	}
}

func (s *OneTimeTokenService) parseBasicAuth(authHeader string) (clientID, clientSecret string, err error) {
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

func (s *OneTimeTokenService) authenticateClient(ctx context.Context, authHeader string) (*models.Client, error) {
	clientID, clientSecret, err := s.parseBasicAuth(authHeader)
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
	return client, nil
}

// POST /auth/onetimetoken/issue
func (s *OneTimeTokenService) Issue(ctx context.Context, authHeader string, req models.OneTimeTokenIssueRequest) (*models.OneTimeTokenIssueResult, error) {
	// 1. RP認証
	_, err := s.authenticateClient(ctx, authHeader)
	if err != nil {
		return nil, err
	}

	// 2. バリデーション
	if req.ResponseType != "id_token token" {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "response_type must be 'id_token token'")
	}
	if req.ClientID == "" || req.ForwardClientID == "" {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "client_id and forward_client_id are required")
	}
	if req.Scope == "" {
		req.Scope = "openid"
	}
	if req.Scope != "openid" {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "scope must be 'openid'")
	}
	// user_id と token は排他
	if (req.UserID == "" && req.Token == "") || (req.UserID != "" && req.Token != "") {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "either user_id or token must be specified (not both)")
	}

	// 3. client_id, forward_client_id の存在確認
	if _, err := s.clientRepo.FindByID(ctx, req.ClientID); err != nil {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "client_id not found")
	}
	if _, err := s.clientRepo.FindByID(ctx, req.ForwardClientID); err != nil {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "forward_client_id not found")
	}

	// 4. ユーザID特定
	var userID string
	if req.UserID != "" {
		if _, err := s.userRepo.FindByID(ctx, req.UserID); err != nil {
			return nil, apperrors.New(apperrors.ErrorInvalidRequest, "user_id not found")
		}
		userID = req.UserID
	} else {
		// token からユーザID取得
		at, err := s.tokenRepo.Find(ctx, req.Token)
		if err != nil {
			return nil, apperrors.New(apperrors.ErrorAccessDenied, "invalid access token")
		}
		if time.Now().After(at.Expires) {
			return nil, apperrors.New(apperrors.ErrorAccessDenied, "access token expired")
		}
		userID = at.UserID
	}

	// 5. ワンタイムトークン生成
	tokenValue, err := generateRandomToken(32)
	if err != nil {
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to generate token")
	}

	ott := &models.OneTimeToken{
		Token:           tokenValue,
		ClientID:        req.ClientID,
		ForwardClientID: req.ForwardClientID,
		UserID:          userID,
		Scope:           req.Scope,
		Expires:         time.Now().Add(oneTimeTokenTTL * time.Second),
		Used:            false,
	}
	if err := s.ottRepo.Save(ctx, ott); err != nil {
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to save token")
	}

	return &models.OneTimeTokenIssueResult{
		Token:  tokenValue,
		Expire: oneTimeTokenTTL,
	}, nil
}

// POST /auth/onetimetoken/authenticate
func (s *OneTimeTokenService) Authenticate(ctx context.Context, authHeader string, req models.OneTimeTokenAuthRequest) (*models.AuthenticateResult, error) {
	// 1. RP認証
	client, err := s.authenticateClient(ctx, authHeader)
	if err != nil {
		return nil, err
	}

	// 2. バリデーション
	if req.AuthenticationType != "token" {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "authentication_type must be 'token'")
	}
	if req.Token == "" {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "token is required")
	}
	if req.Scope != "openid" {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "scope must be 'openid'")
	}

	// 3. ワンタイムトークン検証
	ott, err := s.ottRepo.Find(ctx, req.Token)
	if err != nil {
		return nil, apperrors.New(apperrors.ErrorIncorrectCredential, "token not found")
	}
	if ott.Used {
		return nil, apperrors.New(apperrors.ErrorIncorrectCredential, "token already used")
	}
	if time.Now().After(ott.Expires) {
		return nil, apperrors.New(apperrors.ErrorCredentialExpired, "token expired")
	}
	if ott.ForwardClientID != client.ID {
		return nil, apperrors.New(apperrors.ErrorIncorrectCredential, "client_id mismatch")
	}

	// 4. 使用済みにする
	if err := s.ottRepo.MarkUsed(ctx, req.Token); err != nil {
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to mark token used")
	}

	// 5. ユーザ取得
	user, err := s.userRepo.FindByID(ctx, ott.UserID)
	if err != nil {
		return nil, apperrors.New(apperrors.ErrorServerError, "user not found")
	}

	// 6. トークン生成
	accessToken, _ := generateRandomToken(32)
	refreshToken, _ := generateRandomToken(32)
	idToken, err := generateIDToken(user, client, time.Hour)
	if err != nil {
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to generate id_token")
	}

	// 7. アクセストークン保存
	at := &models.AccessToken{
		Value:    accessToken,
		ClientID: client.ID,
		UserID:   user.ID,
		Scope:    req.Scope,
		Expires:  time.Now().Add(time.Hour),
	}
	if err := s.tokenRepo.Save(ctx, at); err != nil {
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to save access token")
	}

	// 8. リフレッシュトークン保存
	rt := &models.RefreshToken{
		Value:    refreshToken,
		ClientID: client.ID,
		UserID:   user.ID,
		Scope:    req.Scope,
		Expires:  time.Now().Add(24 * time.Hour),
	}
	if err := s.refreshRepo.Save(ctx, rt); err != nil {
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to save refresh token")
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
