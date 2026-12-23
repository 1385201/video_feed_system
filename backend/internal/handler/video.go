package handler

import (
	"net/http"
	"strconv"
	"video_feed_system/internal/middleware"
	"video_feed_system/internal/service"

	"github.com/gin-gonic/gin"
)

type VideoHandler struct {
	svc *service.VideoService
}

func NewVideoHandler(svc *service.VideoService) *VideoHandler {
	return &VideoHandler{svc: svc}
}

type publishVideoReq struct {
	Title       string `json:"title" binding:"required,max=64"`
	Description string `json:"description" binding:"max=255"`
	VideoURL    string `json:"video_url" binding:"required,max=255"`
	CoverURL    string `json:"cover_url" binding:"max=255"`
}

// Publish 发布视频（需要登录，从 Token 拿 AuthorID）
func (h *VideoHandler) Publish(c *gin.Context) {
	var req publishVideoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数不合法: " + err.Error()})
		return
	}

	authorID := c.GetInt64(middleware.AccountIDKey)
	video, err := h.svc.Publish(authorID, req.Title, req.Description, req.VideoURL, req.CoverURL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "发布失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "发布成功",
		"video":   video,
	})
}

// 搜索视频，如果带了查询参数author_id，那就会查询某个用户的视频
func (h *VideoHandler) List(c *gin.Context) {
	limit, _ := strconv.Atoi(c.Query("limit")) //因为service层会有normalizelimit函数兜底
	//搜索某个用户的视频
	if authorStr := c.Query("author_id"); authorStr != "" { //从？后面查询author_id，如果没有则是"",注意区分路径参数c.Param("id")和查询参数
		authorID, err := strconv.ParseInt(authorStr, 10, 64) //10进制，64位，比如10如果按16进制就变成16了
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "author_id 格式错误"})
			return
		}
		videos, err := h.svc.ListByAuthor(authorID, limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"videos": videos})
		return
	}
	//搜索全局视频
	videos, err := h.svc.ListLatest(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"videos": videos})
}
