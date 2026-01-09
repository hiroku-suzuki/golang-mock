package models

// RP(クライアント)を表す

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

// /auth/authenticate のリクエストボディ

type AuthenticateRequest struct {
	UserID             string `json:"user_id"`
	Password           string `json:"password"`
	AuthenticationType string `json:"authentication_type"`
	Scope              string `json:"scope"`
}

// サービス層が controllers に返すビジネスレベルの結果

type AuthenticateResult struct {
	Code         string
	Message      string
	AccessToken  string
	TokenType    string
	ExpiresIn    int64
	RefreshToken string
	IDToken      string
}
