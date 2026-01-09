package repositories

import "auth-mock/models"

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
		Name:     "AQ 太郎",
		KaiNo:    "00000001",
		Email:    "hiroku.suzuki@asia-quest.jp",
		Role:     "member",
		Validity: true,
	},
}

// モック用アカウントデータ
var mockAccounts = map[string]models.Account{
	"000000000001": {
		UserID:            "000000000001",
		KaiinNo:           "00010001",
		UserName:          "AQ 太郎",
		UserNameKana:      "エーキュータロウ",
		MailAddress:       "user01@example.com",
		KeitaiMailAddress: "user01-mobile@example.com",
		Role:              "2",  // 一般
		Validity:          "01", // 有効
		VersionNo:         1,
		// LastPasswordUpdateTS, DeleteTimestamp は空ならレスポンスから省略される
	},
}
