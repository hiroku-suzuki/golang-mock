package models

import "time"

// ワンタイムトークン保存用
type OneTimeToken struct {
	Token           string
	ClientID        string // 発行元クライアントID
	ForwardClientID string // 認証を実行できるクライアントID
	UserID          string
	Scope           string
	Expires         time.Time
	Used            bool
}

// POST /auth/onetimetoken/issue リクエスト
type OneTimeTokenIssueRequest struct {
	ResponseType    string `json:"response_type"`
	ClientID        string `json:"client_id"`
	ForwardClientID string `json:"forward_client_id"`
	UserID          string `json:"user_id,omitempty"`
	Token           string `json:"token,omitempty"`
	Scope           string `json:"scope"`
}

// POST /auth/onetimetoken/issue レスポンス（サービス層）
type OneTimeTokenIssueResult struct {
	Token  string
	Expire int64
}

// POST /auth/onetimetoken/authenticate リクエスト
type OneTimeTokenAuthRequest struct {
	AuthenticationType string `json:"authentication_type"`
	Token              string `json:"token"`
	Scope              string `json:"scope"`
}
