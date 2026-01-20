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

	if s.tokenRepo != nil {
		at := &models.AccessToken{
			Value:    accessToken,
			ClientID: client.ID,
			UserID:   user.ID,
			Scope:    req.Scope,
			Expires:  time.Now().Add(time.Hour),
		}
		if err := s.tokenRepo.Save(ctx, at); err != nil {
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

// /auth/token/verify のメイン処理
func (s *AuthService) VerifyToken(
	ctx context.Context,
	authHeader string,
	req models.TokenVerifyRequest,
) (*models.TokenVerifyResult, error) {

	// 1. RP認証（Basic）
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

	// 2. リクエストバリデーション
	if req.AccessToken == "" || req.ClientID == "" {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "access_token and client_id are required")
	}

	if req.Scope != "" && !strings.Contains(req.Scope, "openid") {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "scope must contain 'openid' when specified")
	}

	if req.AuthorizationInfo != "" && req.AuthorizationInfo != "user_id" {
		return nil, apperrors.New(apperrors.ErrorInvalidRequest, "authorization_info must be 'user_id' or empty")
	}

	// 3. アクセストークンを検索
	if s.tokenRepo == nil {
		// モックなので nil の場合は全部 INVALID_TOKEN 扱いでもよい
		return &models.TokenVerifyResult{AuthResult: "INVALID_TOKEN"}, nil
	}

	at, err := s.tokenRepo.Find(ctx, req.AccessToken)
	if err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			// 存在しないトークン
			return &models.TokenVerifyResult{AuthResult: "INVALID_TOKEN"}, nil
		}
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to load access token")
	}

	now := time.Now()

	// 4. 期限切れチェック
	if now.After(at.Expires) {
		return &models.TokenVerifyResult{AuthResult: "EXPIRED"}, nil
	}

	// 5. 発行先クライアント違い
	if at.ClientID != req.ClientID {
		return &models.TokenVerifyResult{AuthResult: "CLIENT_MISMATCH"}, nil
	}

	// 6. 対象アカウントが存在しないか
	if _, err := s.userRepo.FindByID(ctx, at.UserID); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return &models.TokenVerifyResult{AuthResult: "OWNER_DISAPPEARED"}, nil
		}
		return nil, apperrors.New(apperrors.ErrorServerError, "failed to load user on token verify")
	}

	// 7. スコープ違いチェック（req.Scope に指定がある場合だけ）
	if req.Scope != "" {
		if !isScopeSatisfied(at.Scope, req.Scope) {
			return &models.TokenVerifyResult{AuthResult: "INVALID_SCOPE"}, nil
		}
	}

	// 8. OK
	res := &models.TokenVerifyResult{
		AuthResult: "OK",
	}
	if req.AuthorizationInfo == "user_id" {
		res.UserID = at.UserID
	}

	return res, nil
}

// atScope: "openid profile email", reqScope: "openid userinfo"
func isScopeSatisfied(atScope, reqScope string) bool {
	if reqScope == "" {
		return true
	}
	have := strings.Fields(atScope)
	want := strings.Fields(reqScope)

	set := make(map[string]struct{}, len(have))
	for _, s := range have {
		set[s] = struct{}{}
	}
	for _, s := range want {
		if _, ok := set[s]; !ok {
			return false
		}
	}
	return true
}
