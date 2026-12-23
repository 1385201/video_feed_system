package handler

import (
	"video_feed_system/internal/service"

	"github.com/gin-gonic/gin"
)

type AccountHandler struct {
	svc *service.AccountService
}

func NewAccountHandler(svc *service.AccountService) *AccountHandler {
	return &AccountHandler{svc: svc}
}
func (h *AccountHandler) Register(c *gin.Context) {

}
