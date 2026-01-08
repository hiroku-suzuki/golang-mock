package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"kaiin-mock/controllers"
	"kaiin-mock/repositories"
	"kaiin-mock/services"
)

func main() {
	r := gin.Default()

	// DI（手動）
	repo := repositories.NewInMemoryAtbbKeiyakuRepository()
	svc := services.NewAtbbKeiyakuService(repo)
	ctrl := controllers.NewAtbbKeiyakuController(svc)

	// ルーティング
	api := r.Group("/api")
	{
		api.GET("/AtbbKeiyaku/:kaiinNo", ctrl.GetAtbbKeiyaku)
	}

	addr := ":8080" // 0.0.0.0:8080
	log.Printf("kaiin-mock server starting on %s", addr)

	if err := r.Run(addr); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
