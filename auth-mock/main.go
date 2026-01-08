package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"auth-mock/controllers"
	"auth-mock/repositories"
	"auth-mock/services"
)

func main() {
	// repositories 層
	userRepo := repositories.NewMemoryUserRepository()
	clientRepo := repositories.NewMemoryClientRepository()

	// services 層
	authService := services.NewAuthService(userRepo, clientRepo)

	// controllers 層
	authController := controllers.NewAuthController(authService)

	// Gin ルータ生成
	r := gin.Default()

	// ★ ここで /authapi/auth/authenticate を Gin ハンドラとして登録
	r.POST("/authapi/auth/authenticate", authController.Authenticate)

	addr := ":8080"
	log.Printf("auth-mock Gin server starting on %s", addr)

	if err := r.Run(addr); err != nil { // Gin が ListenAndServe まで面倒を見てくれる
		log.Fatalf("server failed: %v", err)
	}
}
