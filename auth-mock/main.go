package main

import (
	"log"
	"net/http"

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

	// ルーティング
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/authenticate", authController.Authenticate)

	addr := ":8080"
	log.Printf("auth-mock server starting on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
