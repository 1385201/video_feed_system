package handler

import (
	"net/http"
	"video_feed_system/internal/middleware"
	"video_feed_system/internal/service"

	"github.com/gin-gonic/gin"
)

type AccountHandler struct {
	svc *service.AccountService
}

func NewAccountHandler(svc *service.AccountService) *AccountHandler {
	return &AccountHandler{svc: svc}
}

type registerReq struct {
	Username string `json:"username" binding:"required,min=3,max=32"`
	Password string `json:"password" binding:"required,min=6,max=64"`
}

func (h *AccountHandler) Register(c *gin.Context) {
	// 1. 解析并校验前端传来的 JSON
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数不合法: " + err.Error()})
		return
	}

	//真正的步骤
	// 2. 调用 Service 层执行注册业务，
	account, err := h.svc.Register(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 3. 返回成功结果（PasswordHash 带了 json:"-"，不会泄露）
	c.JSON(http.StatusOK, gin.H{
		"message": "注册成功",
		"account": account,
	})
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AccountHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数不合法: " + err.Error()})
		return
	}

	account, token, err := h.svc.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "登录成功",
		"token":   token,
		"account": account,
	})
}

func (h *AccountHandler) Me(c *gin.Context) {
	accountID := c.GetInt64(middleware.AccountIDKey)
	c.JSON(http.StatusOK, gin.H{"account_id": accountID})
}
