package routes

import (
	"banking-system/internal/handler"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	router *gin.Engine,
	accountHandler *handler.AccountHandler,
) {

	api := router.Group("/api/v1")

	{
		api.POST("/accounts", accountHandler.CreateAccount)
		api.GET("/accounts/:account_id", accountHandler.GetAccountByID)
	}
}
