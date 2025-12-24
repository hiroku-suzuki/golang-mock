package main

import (
	"log"
	"net/http"

	"example.com/auth-mock/controllers"
	"example.com/auth-mock/repositories"
	"example.com/auth-mock/services"
)

func main() {
	// repositories層の初期化
	userRepo := repositories.NewMemoryUserRepository()
	clientRepo := repositories.NewMemoryClientRepository()
	tokenRepo := repositories.NewMemoryAccessTokenRepository()

	// services層の初期化
	authService := services.NewAuthService(userRepo, clientRepo, tokenRepo) // 依存性を注入

	// controllers層の初期化
	authController := controllers.NewAuthController(authService) // 依存性を注入

	// ルーティング
	mux := http.NewServeMux() // ルーターの作成
	// mux.HandleFunc("/auth/authenticate", authController.Authenticate) // ルート登録
	mux.HandleFunc("/authapi/auth/authenticate", authController.Authenticate)
	// mux.HandleFunc("/auth/token/verify", authController.TokenVerify)
	mux.HandleFunc("/authapi//auth/token/verify", authController.TokenVerify)

	addr := ":8080"
	log.Printf("auth-mock server starting on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
