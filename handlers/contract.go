package handlers

import (
	"net/http"
	"qiaopan/backend/database"
	"qiaopan/backend/models"
	"qiaopan/backend/utils"
	"time"

	"github.com/gin-gonic/gin"
)

// GetContracts 获取合约列表
func GetContracts(c *gin.Context) {
	userID, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
			"data":    nil,
		})
		return
	}

	var contracts []models.Contract
	query := database.DB.Where("producer_id = ? OR consumer_id = ?", userID, userID)
	
	if err := query.Find(&contracts).Error; err != nil {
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
		"data":    contracts,
	})
}

type CreateContractRequest struct {
	Type             models.ContractType   `json:"type" binding:"required"`
	ConsumerID       string                `json:"consumerId"`
	ProductName      string                `json:"productName" binding:"required"`
	ProductCategory  string                `json:"productCategory"`
	EstimatedYield   float64               `json:"estimatedYield"`
	Quantity         float64               `json:"quantity" binding:"required"`
	Unit             string                `json:"unit"`
	LatestDeliveryDate string              `json:"latestDeliveryDate"`
	QualityStandard   string               `json:"qualityStandard"`
	PenaltyRate       float64              `json:"penaltyRate"`
	PriceFormula      string               `json:"priceFormula"`
	Price             float64              `json:"price" binding:"required"`
}

// CreateContract 创建合约
func CreateContract(c *gin.Context) {
	userID, exists := c.Get("userId")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未授权",
			"data":    nil,
		})
		return
	}

	var req CreateContractRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误: " + err.Error(),
			"data":    nil,
		})
		return
	}

	contract := models.Contract{
		ID:              utils.GenerateID(),
		Type:            req.Type,
		ProducerID:      userID.(string),
		ConsumerID:      req.ConsumerID,
		ProductName:     req.ProductName,
		ProductCategory: req.ProductCategory,
		EstimatedYield:  req.EstimatedYield,
		Quantity:        req.Quantity,
		Unit:            req.Unit,
		QualityStandard: req.QualityStandard,
		PenaltyRate:     req.PenaltyRate,
		PriceFormula:    req.PriceFormula,
		Price:           req.Price,
		Status:          models.StatusPending,
	}

	if req.LatestDeliveryDate != "" {
		if deliveryDate, err := time.Parse("2006-01-02T15:04:05Z07:00", req.LatestDeliveryDate); err == nil {
			contract.LatestDeliveryDate = deliveryDate
		} else if deliveryDate, err := time.Parse("2006-01-02", req.LatestDeliveryDate); err == nil {
			contract.LatestDeliveryDate = deliveryDate
		}
	}

	if req.PriceFormula == "" {
		contract.PriceFormula = "fixed"
	}

	if err := database.DB.Create(&contract).Error; err != nil {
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
		"data":    contract,
	})
}
