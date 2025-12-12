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

	// services層の初期化
	authService := services.NewAuthService(userRepo, clientRepo)

	// controllers層の初期化
	authController := controllers.NewAuthController(authService)

	// ルーティング
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/authenticate", authController.Authenticate)

	addr := ":8080"
	log.Printf("auth-mock server starting on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
