package main

// RP(クライアント)を表現
// 実運用なら DB に持つ情報だが、モックなのでメモリ上に固定で定義する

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

// API共通レスポンス用
// 成功時は code=success + 各種トークン
// エラー時は code=invalid_XXX + message にエラー内容
type AuthenticateResponse struct {
	Code         string `json:"code"`
	Message      string `json:"message,omitempty"`
	AccessToken  string `json:"access_token,omitempty"`
	TokenType    string `json:"token_type,omitempty"`
	ExpiresIn    int64  `json:"expires_in,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	IDToken      string `json:"id_token,omitempty"`
}

// モック用のインメモリデータ
var mockClients = map[string]Client{
	// client_id: "sample-client", client_secret: "client-secret-123"
	"sample-client": {
		ID:     "sample-client",
		Secret: "client-secret-123",
		Name:   "Sample RP",
	},
}

var mockUsers = map[string]User{
	"user01": {
		ID:       "user01",
		Password: "password123",
		Name:     "山田 太郎",
		KaiNo:    "KAI0001",
		Email:    "taro.yamada@example.com",
		Role:     "member",
		Validity: true,
	},
}
