package repositories

import "example.com/auth-mock/models"

// あくまでモック用データであり、RDBではなくmapオブジェクトで代用する

// RP認証に使うクライアントIDとクライアントシークレット
var mockClients = map[string]models.Client{
	"sample-client": {
		ID:     "sample-client",
		Secret: "client-secret-123",
		Name:   "Sample RP",
	},
}

// ユーザ認証に使うユーザIDとパスワード、その他ユーザ情報のセット
var mockUsers = map[string]models.User{
	"000000000001": {
		ID:       "000000000001",
		Password: "password123",
		Name:     "山田 太郎",
		KaiNo:    "00010001",
		Email:    "taro.yamada@example.com",
		Role:     "member",
		Validity: true,
	},
}
