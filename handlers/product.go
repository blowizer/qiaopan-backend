package handlers

import (
	"net/http"
	"time"
	"qiaopan/backend/database"
	"qiaopan/backend/models"
	"qiaopan/backend/utils"

	"github.com/gin-gonic/gin"
)

// GetProducts 获取产品列表
func GetProducts(c *gin.Context) {
	userID, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
			"data":    nil,
		})
		return
	}

	var products []models.Product
	query := database.DB.Where("producer_id = ?", userID)
	
	if err := query.Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "查询失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    products,
	})
}

type CreateProductRequest struct {
	Name         string  `json:"name" binding:"required"`
	Category     string  `json:"category"`
	Quantity     float64 `json:"quantity" binding:"required"`
	Unit         string  `json:"unit"`
	Price        float64 `json:"price" binding:"required"`
	QualityGrade  models.QualityGrade `json:"qualityGrade"`
	Description  string  `json:"description"`
	DeliveryDate string  `json:"deliveryDate"`
}

// CreateProduct 创建产品
func CreateProduct(c *gin.Context) {
	userID, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
			"data":    nil,
		})
		return
	}

	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	// 获取生产者信息
	var producer models.User
	if err := database.DB.Where("id = ?", userID).First(&producer).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "用户不存在",
			"data":    nil,
		})
		return
	}

	product := models.Product{
		ID:           utils.GenerateID(),
		Name:         req.Name,
		Category:     req.Category,
		Quantity:     req.Quantity,
		Unit:         req.Unit,
		Price:        req.Price,
		Status:       models.ProductStatusPending,
		ProducerID:   userID.(string),
		ProducerName: producer.Nickname,
		QualityGrade: req.QualityGrade,
		Description:  req.Description,
	}

	if product.QualityGrade == "" {
		product.QualityGrade = models.GradeB
	}

	if req.DeliveryDate != "" {
		if deliveryDate, err := time.Parse("2006-01-02T15:04:05Z07:00", req.DeliveryDate); err == nil {
			product.DeliveryDate = &deliveryDate
		} else if deliveryDate, err := time.Parse("2006-01-02", req.DeliveryDate); err == nil {
			product.DeliveryDate = &deliveryDate
		}
	}

	if err := database.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建失败: " + err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "创建成功",
		"data":    product,
	})
}
