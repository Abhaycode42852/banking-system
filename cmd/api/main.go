package main

import (
	"log"

	"banking-system/internal/config"
	"banking-system/internal/database"
	"banking-system/internal/logger"

	"go.uber.org/zap"
)

func main() {
	cfg, err := config.LoadConfig()

	if err != nil {
		log.Fatal(err)
	}

	appLogger, err := logger.NewLogger()

	if err != nil {
		log.Fatal(err)
	}

	db, err := database.NewPostgres(cfg)
	if err != nil {
		appLogger.Fatal("database connection failed",
			zap.Error(err),
		)

	}

	defer db.Close()

	appLogger.Info("database Connected")
	appLogger.Info("Config loaded Sucessfully")

	_ = cfg
}
