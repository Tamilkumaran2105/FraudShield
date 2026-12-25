package main

import (
	"log"

	"github.com/Tamilkumaran2105/FraudShield/internal/config"
	"github.com/Tamilkumaran2105/FraudShield/internal/handlers"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	handlers.NewHealthHandler().RegisterRoutes(router)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("run API server: %v", err)
	}
}
