package handlers

import (
	"net/http"
	"qiaopan/backend/blockchain"

	"github.com/gin-gonic/gin"
)

// GetTraceability 获取溯源信息
func GetTraceability(c *gin.Context) {
	entityID := c.Param("id")
	if entityID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "实体ID不能为空",
			"data":    nil,
		})
		return
	}

	service := blockchain.NewBlockchainService()
	blocks, err := service.GetTraceability(entityID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": err.Error(),
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "success",
		"data":    blocks,
	})
}

// VerifyHash 验证哈希
func VerifyHash(c *gin.Context) {
	hash := c.Param("hash")
	if hash == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "哈希值不能为空",
			"data":    nil,
		})
		return
	}

	service := blockchain.NewBlockchainService()
	valid, block := service.VerifyData(hash)
	if !valid {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    404,
			"message": "哈希值不存在或无效",
			"data":    nil,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": "验证成功",
		"data":    block,
	})
}

// GetBlockchainInfo 获取区块链信息
func GetBlockchainInfo(c *gin.Context) {
	bc := blockchain.GetBlockchain()
	latestBlock := bc.GetLatestBlock()

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"message": "success",
		"data": gin.H{
			"height":      bc.GetHeight(),
			"latestBlock": latestBlock,
			"isValid":     bc.ValidateChain(),
		},
	})
}

