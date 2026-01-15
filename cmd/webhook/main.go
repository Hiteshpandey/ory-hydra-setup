package main

import (
	"flag"
	"fmt"
	"os"

	"cpaas_oauth_wrapper/internal/config"
	"cpaas_oauth_wrapper/internal/handler"
	"cpaas_oauth_wrapper/internal/repository"
	"cpaas_oauth_wrapper/internal/service"
	"cpaas_oauth_wrapper/pkg/database"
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
		cfg.Server.Port = "8082"
	}

	// Create logger
	log := logger.New("WEBHOOK")
	log.Info("Starting Webhook Service on port %s", cfg.Server.Port)

	// Connect to database (optional)
	var repo *repository.UserRepository
	if cfg.Database.Host != "" {
		db, err := database.Connect(database.Config{
			Host:               cfg.Database.Host,
			Port:               cfg.Database.Port,
			User:               cfg.Database.User,
			Password:           cfg.Database.Password,
			DBName:             cfg.Database.DBName,
			SSLMode:            cfg.Database.SSLMode,
			Timeout:            cfg.Database.Timeout,
			MaxConnections:     cfg.Database.MaxConnections,
			MaxIdleConnections: cfg.Database.MaxIdleConnections,
		})
		if err != nil {
			log.Warn("Database connection failed: %v (continuing without DB)", err)
		} else {
			log.Info("Connected to database")
			defer db.Close()
			repo = repository.NewUserRepository(db)
		}
	}

	// Create services
	dlrService := service.NewDLRService(repo)

	// Create Gin router
	r := gin.Default()

	// Create and setup DLR handler
	dlrHandler := handler.NewDLRHandler(dlrService)
	dlrHandler.SetupRoutes(r)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Info("Webhook Service listening on %s", addr)

	if err := r.Run(addr); err != nil {
		log.Error("Failed to start server: %v", err)
		os.Exit(1)
	}
}
