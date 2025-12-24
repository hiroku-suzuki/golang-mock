package services

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"

	"example.com/auth-mock/models"
)

// ランダム英数字っぽいトークン生成

func generateRandomToken(length int) (string, error) {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	token := base64.RawURLEncoding.EncodeToString(b)
	if len(token) > length {
		token = token[:length]
	}
	return token, nil
}

// IDトークン用クレーム

type IDTokenClaims struct {
	Aud      string `json:"aud"`
	Sub      string `json:"sub"`
	Name     string `json:"name"`
	KaiNo    string `json:"kaiNo"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Validity string `json:"validity"`
	jwt.RegisteredClaims
}

// HS256 + クライアントシークレットで署名

func generateIDToken(user *models.User, client *models.Client, ttl time.Duration) (string, error) {
	now := time.Now()

	claims := IDTokenClaims{
		Aud:      client.ID,
		Sub:      user.ID,
		Name:     user.Name,
		KaiNo:    user.KaiNo,
		Email:    user.Email,
		Role:     "1",  // 管理者 1
		Validity: "01", // 有効 01
		RegisteredClaims: jwt.RegisteredClaims{
			// Audience:  []string{client.ID},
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
