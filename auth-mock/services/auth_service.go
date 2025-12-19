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
	tokenRepo  repositories.AccessTokenRepository
}

func NewAuthService(
	userRepo repositories.UserRepository,
	clientRepo repositories.ClientRepository,
	tokenRepo repositories.AccessTokenRepository,
) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		clientRepo: clientRepo,
		tokenRepo:  tokenRepo,
	}
}

// RP Client IDとClient Secretをbase64デコードして取り出す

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

	// ClientIDがデータベースにあるか確認
	client, err := s.clientRepo.FindByID(ctx, clientID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return nil, apperrors.New(apperrors.ErrorInvalidClient, "client not found")
		}
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to load client")
	}

	// Client Secretがデータベースにあるか確認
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

	// 4. アクセストークン、IDトークン生成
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

	// 5. アクセストークン保存（/auth/token/verifyで検証のために使用）
	if s.tokenRepo != nil {
		t := &models.AccessToken{
			Value:     accessToken,
			UserID:    user.ID,
			ClientID:  client.ID,
			Scope:     req.Scope,
			ExpiresAt: time.Now().Add(time.Hour),
		}
		if err := s.tokenRepo.Save(ctx, t); err != nil {
			return nil, apperrors.New(apperrors.ErrorServerError, "failed to store access token")
		}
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

// アクセストークン検証
func (s *AuthService) VerifyAccessToken(ctx context.Context, authHeader string, req models.TokenVerifyRequest) (*models.TokenVerifyResult, error) {
	/*
		ToDo:
			1. 受け取ったauthHeaderからRP認証する
			2. reqからアクセストークンを取り出して検証する
	*/

	/*
		1. AuthorizationヘッダからClientID、Client Secretを取り出す
		  それらに該当するものがあるかをデータベースに確認する（RP認証）
	*/
	clientID, clientSecret, err := parseBasicAuth(authHeader)
	if err != nil {
		return nil, apperrors.New(apperrors.ErrorInvalidClient, "client(RP) authentication failed.")
	}

	client, err := s.clientRepo.FindByID(ctx, clientID)
	if err != nil {
		return nil, apperrors.New(apperrors.ErrorInvalidClient, "client not found.")
	}

	if client.Secret != clientSecret {
		return nil, apperrors.New(apperrors.ErrorInvalidClient, "invalid client secret.")
	}

	switch {
	case req.AccessToken == "" || req.ClientID == "":
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "access_token and client_id are required")

	case req.Scope != "" && !strings.Contains(req.Scope, "openid"):
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "scope must contain 'openid' when specified")

	case req.AuthorizationInfo != "" && req.AuthorizationInfo != "user_id":
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "authorization_info must be 'user_id' or empty")
	}

	/*
		2. アクセストークンが登録されているものかを確認する
	*/
	token, err := s.tokenRepo.Find(ctx, req.AccessToken)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			// 存在しないトークン
			return &models.TokenVerifyResult{AuthResult: "INVALID_TOKEN"}, nil
		}
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to load access token")
	}

	// 3. 期限切れチェック
	if time.Now().After(token.ExpiresAt) {
		return &models.TokenVerifyResult{AuthResult: "EXPIRED"}, nil
	}

	// 4. 発行先クライアントの一致チェック
	if req.ClientID != token.ClientID {
		return &models.TokenVerifyResult{AuthResult: "CLIENT_MISMATCH"}, nil
	}

	// 5. トークン所有者の存在チェック
	user, err := s.userRepo.FindByID(ctx, token.UserID)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return &models.TokenVerifyResult{AuthResult: "OWNER_DISAPPEARED"}, nil
		}
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to load user for token owner")
	}

	// 6. スコープ検証（トークン側の scope に openid が含まれているか）
	if req.Scope != "" {
		if !strings.Contains(token.Scope, "openid") {
			return &models.TokenVerifyResult{AuthResult: "INVALID_SCOPE"}, nil
		}
	}

	// 7. 正常系
	result := &models.TokenVerifyResult{AuthResult: "OK"}
	if req.AuthorizationInfo == "user_id" {
		result.UserID = user.ID
	}

	return result, nil
}
