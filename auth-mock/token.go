package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

// ランダム英数字32文字のトークンを生成
// モックなので、簡易的に base64 を使って 32 文字に整形

func generateRandomToken(length int) (string, error) {
	// length より少し多めにランダムバイトを確保
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	// URL セーフな base64 に変換
	token := base64.RawURLEncoding.EncodeToString(bytes)

	if len(token) > length {
		token = token[:length]
	}

	return token, nil
}

// ID トークン用クレーム

type IDTokenClaims struct {
	Sub      string `json:"sub"`
	Name     string `json:"name"`
	KaiNo    string `json:"kaiNo"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Validity bool   `json:"validity"`
	jwt.RegisteredClaims
}

// HS256 + クライアントシークレットで署名した ID トークンを作成

func generateIDToken(user User, client Client, ttl time.Duration) (string, error) {
	now := time.Now()

	claims := IDTokenClaims{
		Sub:      user.ID,
		Name:     user.Name,
		KaiNo:    user.KaiNo,
		Email:    user.Email,
		Role:     user.Role,
		Validity: user.Validity,
		RegisteredClaims: jwt.RegisteredClaims{
			Audience:  []string{client.ID},
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "auth-mock-server",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signed, err := token.SignedString([]byte(client.Secret))
	if err != nil {
		return "", fmt.Errorf("failed to sign id_token: %w", err)
	}

	return signed, nil
}
