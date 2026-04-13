package models

import "time"

// 保存用アクセストークン
type AccessToken struct {
	Value    string    // アクセストークン値
	ClientID string    // 発行クライアントID
	UserID   string    // ユーザID
	Scope    string    // "openid profile email" のようなスペース区切り
	Expires  time.Time // 有効期限
}

// 保存用リフレッシュトークン
type RefreshToken struct {
	Value    string
	ClientID string
	UserID   string
	Scope    string
	Expires  time.Time
}

// POST /auth/refreshtoken/refresh リクエスト
type RefreshTokenRequest struct {
	GrantType    string `json:"grant_type"`
	RefreshToken string `json:"refresh_token"`
	Scope        string `json:"scope"`
}

// /auth/token/verify のリクエスト
type TokenVerifyRequest struct {
	AccessToken       string `json:"access_token"`
	ClientID          string `json:"client_id"`
	Scope             string `json:"scope,omitempty"`
	AuthorizationInfo string `json:"authorization_info,omitempty"`
}

// /auth/token/verify のサービス層返却値
type TokenVerifyResult struct {
	AuthResult string // "OK", "INVALID_TOKEN", ...
	UserID     string // authorization_info = "user_id" のときだけセット
}
