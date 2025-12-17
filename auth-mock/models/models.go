package models

import "time"

// リポジトリ層で扱うデータ構造体
// RP(クライアント)

type Client struct {
	ID     string
	Secret string
	Name   string
}

// 認証対象ユーザ

type User struct {
	ID       string
	Password string
	Name     string
	KaiNo    string
	Email    string
	Role     string
	Validity bool
}

// サービス層が handler に返す結果

type AuthenticateResult struct {
	Code         string
	Message      string
	AccessToken  string
	TokenType    string
	ExpiresIn    int64
	RefreshToken string
	IDToken      string
}

// HTTP リクエストをこの構造体に埋め込む（コントローラ層で使用）

type AuthenticateRequest struct {
	UserID             string `json:"user_id"`
	Password           string `json:"password"`
	AuthenticationType string `json:"authentication_type"`
	Scope              string `json:"scope"`
}

// アクセストークンを表すドメインモデル
// Authenticate 成功時に生成し、repositories 層経由で保存しておく。

type AccessToken struct {
	Value     string    // 実際のアクセストークン文字列
	UserID    string    // トークン所有者ユーザID
	ClientID  string    // 発行元クライアントID
	Scope     string    // 発行時のスコープ（"openid profile" など）
	ExpiresAt time.Time // 有効期限（EXPIRED 判定用）
}

// /auth/token/verify のリクエストボディ（コントローラ、サービス間で使用）

type TokenVerifyRequest struct {
	AccessToken       string `json:"access_token"`
	ClientID          string `json:"client_id"`
	Scope             string `json:"scope"`
	AuthorizationInfo string `json:"authorization_info"`
}

// サービス層が controllers に返す検証結果

type TokenVerifyResult struct {
	AuthResult string
	UserID     string // authorization_info が "user_id" のときに設定
}
