package handler

import (
	"net/http"

	"banking-system/internal/errors"
	"banking-system/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AccountHandler struct {
	accountService *service.AccountService
}

func NewAccountHandler(
	accountService *service.AccountService,
) *AccountHandler {
	return &AccountHandler{
		accountService: accountService,
	}
}

type CreateAccountRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (h *AccountHandler) CreateAccount(
	c *gin.Context,
) {

	var req CreateAccountRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}

	account, err := h.accountService.CreateAccount(
		c.Request.Context(),
		req.Name,
		req.Email,
	)
	if err != nil {
		httpErr := errors.MapError(err)

		c.JSON(
			httpErr.StatusCode,
			gin.H{
				"error": httpErr.Message,
			},
		)
		return
	}

	c.JSON(
		http.StatusCreated,
		account,
	)
}

func (h *AccountHandler) GetAccountByID(
	c *gin.Context,
) {

	accountID := c.Param("account_id")

	id, err := uuid.Parse(accountID)
	if err != nil {
		c.JSON(
			http.StatusBadRequest,
			gin.H{
				"error": "invalid account id",
			},
		)
		return
	}

	account, err := h.accountService.GetAccountByID(
		c.Request.Context(),
		id,
	)
	if err != nil {
		c.JSON(
			http.StatusNotFound,
			gin.H{
				"error": err.Error(),
			},
		)
		return
	}

	c.JSON(
		http.StatusOK,
		account,
	)
}
