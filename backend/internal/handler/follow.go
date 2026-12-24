package handler

import (
	"errors"
	"net/http"
	"strconv"
	"video_feed_system/internal/middleware"
	"video_feed_system/internal/service"

	"github.com/gin-gonic/gin"
)

type FollowHandler struct {
	svc *service.FollowService
}

func NewFollowHandler(svc *service.FollowService) *FollowHandler {
	return &FollowHandler{svc: svc}
}

// Follow 关注博主：POST /api/v1/follows/:vlogger_id
func (h *FollowHandler) Follow(c *gin.Context) {
	// 1. 从路径参数解析 vlogger_id（c.Param）
	vloggerID, err := strconv.ParseInt(c.Param("vlogger_id"), 10, 64)
	if err != nil || vloggerID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "vlogger_id 格式错误"})
		return

	}
	// 2. 从 JWT 中间件取出当前登录用户 id（followerID）
	followerID := c.GetInt64(middleware.AccountIDKey)
	// 3. 调用 h.svc.Follow
	if err := h.svc.Follow(followerID, vloggerID); err != nil {
		//关注自己
		if errors.Is(err, service.ErrCannotFollowSelf) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		//关注的人不存在
		if errors.Is(err, service.ErrVloggerNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		//已经关注过了
		if errors.Is(err, service.ErrAlreadyFollowing) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		//其他问题
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal service error"})
		return

	}
	// 4. 按错误类型返回不同状态码：
	//    - ErrCannotFollowSelf / ErrAlreadyFollowing -> 400
	//    - ErrVloggerNotFound -> 404
	//    - 其它 -> 500
	// 5. 成功返回 {"message": "关注成功"}

	c.JSON(http.StatusOK, gin.H{"message": "关注成功"})
}

// UnFollow 取消关注：DELETE /api/v1/follows/:vlogger_id
func (h *FollowHandler) UnFollow(c *gin.Context) {
	// 1. 解析 vlogger_id
	vloggerID, err := strconv.ParseInt(c.Param("vlogger_id"), 10, 64)
	if err != nil || vloggerID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "vlogger_id 格式错误"})
		return
	}
	// 2. 取出当前登录用户 id
	followerID := c.GetInt64(middleware.AccountIDKey)
	// 3. 调用 h.svc.UnFollow
	if err := h.svc.UnFollow(followerID, vloggerID); err != nil {
		//不存在followerID,关注vloggerID
		if errors.Is(err, service.ErrNotFollowing) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		//内部服务器问题
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal service error"})
		return
	}

	// 4. ErrNotFollowing -> 404；其它错误 -> 500
	c.JSON(http.StatusOK, gin.H{"message": "已取消关注"})
	// 5. 成功返回 {"message": "已取消关注"}
}

// ListFollowing 查我关注的博主：GET /api/v1/follows/following
func (h *FollowHandler) ListFollowing(c *gin.Context) {
	// 1. 取出当前登录用户 id
	followerID := c.GetInt64(middleware.AccountIDKey)
	// 2. 调用 h.svc.ListFollowing
	accounts, err := h.svc.ListFollowing(followerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal service error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"following": accounts})
	// 3. 成功返回 {"following": accounts}
}

// ListFollowers 查我的粉丝：GET /api/v1/follows/followers
func (h *FollowHandler) ListFollowers(c *gin.Context) {
	// 1. 取出当前登录用户 id
	followerID := c.GetInt64(middleware.AccountIDKey)
	// 2. 调用 h.svc.ListFollowers
	accounts, err := h.svc.ListFollowers(followerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal service error"})
		return
	}
	// 3. 成功返回 {"followers": accounts}
	c.JSON(http.StatusOK, gin.H{"followers": accounts})
}

// GetCounts 查关注数和粉丝数：GET /api/v1/follows/counts
func (h *FollowHandler) GetCounts(c *gin.Context) {
	// 1. 取出当前登录用户 id
	followerID := c.GetInt64(middleware.AccountIDKey)
	// 2. 调用 h.svc.GetCounts
	followingCounts, followersCounts, err := h.svc.GetCounts(followerID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal service error"})
		return
	}
	// 3. 成功返回 {"following_count": ..., "follower_count": ...}
	c.JSON(http.StatusOK, gin.H{"following_count": followingCounts, "follower_count": followersCounts})
}
