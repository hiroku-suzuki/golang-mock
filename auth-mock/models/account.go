package models

// アカウント情報
type Account struct {
	UserID               string `json:"userId"`                                // アカウントID
	KaiinNo              string `json:"kaiinNo,omitempty"`                     // 会員番号（あれば）
	UserName             string `json:"userName"`                              // ユーザ名
	UserNameKana         string `json:"userNamekana,omitempty"`                // ユーザ名（カナ）
	MailAddress          string `json:"mailAddress"`                           // メールアドレス
	KeitaiMailAddress    string `json:"keitaiMailAddress,omitempty"`           // メールアドレス（携帯用）
	Role                 string `json:"role"`                                  // ロール 0/1/2
	Validity             string `json:"validity"`                              // 有効状態 01/02/03
	VersionNo            int    `json:"versionNo"`                             // 楽観的排他制御用バージョン
	LastPasswordUpdateTS string `json:"lastPasswordUpdateTimestamp,omitempty"` // 最終PW更新日時 yyyy/MM/dd HH:mm:ss
	DeleteTimestamp      string `json:"deleteTimestamp,omitempty"`             // 削除日時 yyyy/MM/dd HH:mm:ss
}
