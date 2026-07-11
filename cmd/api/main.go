package main

import (
	"log"
	"strconv"

	"banking-system/internal/config"
	"banking-system/internal/database"
	"banking-system/internal/handler"
	"banking-system/internal/logger"
	"banking-system/internal/repository"
	"banking-system/internal/routes"
	"banking-system/internal/service"

	"github.com/gin-gonic/gin"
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
		appLogger.Fatal(
			"database connection failed",
			zap.Error(err),
		)
	}

	defer db.Close()

	accountRepo := repository.NewAccountRepository(db)

	accountService := service.NewAccountService(
		accountRepo,
	)

	accountHandler := handler.NewAccountHandler(
		accountService,
	)

	router := gin.Default()

	routes.RegisterRoutes(
		router,
		accountHandler,
	)

	appLogger.Info("database connected")
	appLogger.Info("config loaded successfully")

	if err := router.Run(":" + strconv.Itoa(cfg.Server.Port)); err != nil {
		appLogger.Fatal(
			"server startup failed",
			zap.Error(err),
		)
	}
}
