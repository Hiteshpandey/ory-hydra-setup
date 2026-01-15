package main

import (
	"flag"
	"fmt"
	"os"

	"cpaas_oauth_wrapper/internal/config"
	"cpaas_oauth_wrapper/internal/handler"
	"cpaas_oauth_wrapper/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	// Parse command line flags
	configPath := flag.String("config", "config.yaml", "Path to config file")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Error("Failed to load config: %v", err)
		os.Exit(1)
	}

	// Set defaults
	if cfg.Server.Port == "" {
		cfg.Server.Port = "8081"
	}
	if cfg.Hydra.PublicURL == "" {
		cfg.Hydra.PublicURL = "http://localhost:4444"
	}

	// Create logger
	log := logger.New("OAUTH")
	log.Info("Starting OAuth Service on port %s", cfg.Server.Port)

	// Create Gin router
	r := gin.Default()

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "oauth"})
	})

	// Create and setup OAuth handler
	oauthHandler := handler.NewOAuthHandler(cfg.Hydra.PublicURL, cfg.Auth.TokenHookSecret)
	oauthHandler.SetupRoutes(r)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Info("OAuth Service listening on %s", addr)

	if err := r.Run(addr); err != nil {
		log.Error("Failed to start server: %v", err)
		os.Exit(1)
	}
}
