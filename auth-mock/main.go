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
	accountRepo := repositories.NewMemoryAccountRepository()
	tokenRepo := repositories.NewMemoryAccessTokenRepository()
	refreshRepo := repositories.NewMemoryRefreshTokenRepository()
	ottRepo := repositories.NewMemoryOneTimeTokenRepository()

	// services 層
	authService := services.NewAuthService(userRepo, clientRepo, tokenRepo, refreshRepo)
	accountService := services.NewAccountService(clientRepo, accountRepo)
	ottService := services.NewOneTimeTokenService(clientRepo, userRepo, tokenRepo, ottRepo, refreshRepo)

	// controllers 層
	authController := controllers.NewAuthController(authService)
	accountController := controllers.NewAccountController(accountService)
	ottController := controllers.NewOneTimeTokenController(ottService)

	// Gin ルータ生成
	r := gin.Default()

	// ハンドラとして登録
	r.POST("/authapi/auth/authenticate", authController.Authenticate)
	r.GET("/authapi/account/:id", accountController.GetByID)
	r.POST("/authapi/auth/token/verify", authController.TokenVerify)
	r.POST("/authapi/auth/refreshtoken/refresh", authController.RefreshToken)
	r.POST("/authapi/auth/onetimetoken/issue", ottController.Issue)
	r.POST("/authapi/auth/onetimetoken/authenticate", ottController.Authenticate)

	addr := ":8080"
	log.Printf("auth-mock Gin server starting on %s", addr)

	if err := r.Run(addr); err != nil { // Gin が ListenAndServe まで面倒を見てくれる
		log.Fatalf("server failed: %v", err)
	}
}
