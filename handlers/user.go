package handlers

import (
	"net/http"

	"qiaopan/backend/database"
	"qiaopan/backend/models"

	"github.com/gin-gonic/gin"
)

// GetUserInfo 获取当前用户信息
func GetUserInfo(c *gin.Context) {
	userID, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
			"data":    nil,
		})
		return
	}

	var user models.User
	if err := database.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "用户不存在",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    user.ToUserInfo(),
	})
}

type UpdateUserInfoRequest struct {
	Nickname    string                 `json:"nickname"`
	Avatar      string                 `json:"avatar"`
	Phone       string                 `json:"phone"`
	Email       string                 `json:"email"`
	Location    map[string]interface{} `json:"location"`
}

// UpdateUserInfo 更新用户信息
func UpdateUserInfo(c *gin.Context) {
	userID, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
			"data":    nil,
		})
		return
	}

	var req UpdateUserInfoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	var user models.User
	if err := database.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "用户不存在",
			"data":    nil,
		})
		return
	}

	// 更新字段
	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.Phone != "" {
		user.Phone = req.Phone
	}
	if req.Email != "" {
		user.Email = req.Email
	}

	// 更新位置信息
	if req.Location != nil {
		if country, ok := req.Location["country"].(string); ok {
			user.Country = country
		}
		if province, ok := req.Location["province"].(string); ok {
			user.Province = province
		}
		if city, ok := req.Location["city"].(string); ok {
			user.City = city
		}
		if district, ok := req.Location["district"].(string); ok {
			user.District = district
		}
		if town, ok := req.Location["town"].(string); ok {
			user.Town = town
		}
		if village, ok := req.Location["village"].(string); ok {
			user.Village = village
		}
	}

	if err := database.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "更新失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "更新成功",
		"data":    user.ToUserInfo(),
	})
}

