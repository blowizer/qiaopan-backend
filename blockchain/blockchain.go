package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

// Block 区块结构
type Block struct {
	Index        int64          `json:"index"`
	Timestamp    time.Time      `json:"timestamp"`
	Data         BlockData      `json:"data"`
	PreviousHash string         `json:"previousHash"`
	Hash         string         `json:"hash"`
	Nonce        int64          `json:"nonce"`
}

// BlockData 区块数据
type BlockData struct {
	Type        string                 `json:"type"`        // contract, product, delivery, quality_check
	EntityID    string                 `json:"entityId"`    // 实体ID（合约ID、产品ID等）
	Action      string                 `json:"action"`      // create, update, deliver, check
	Content     map[string]interface{} `json:"content"`     // 具体内容
	OperatorID  string                 `json:"operatorId"`  // 操作者ID
	OperatorRole string                `json:"operatorRole"` // 操作者角色
}

// Blockchain 区块链结构
type Blockchain struct {
	Chain  []Block `json:"chain"`
	height int64
}

var bc *Blockchain

// InitBlockchain 初始化区块链
func InitBlockchain() {
	if bc == nil {
		bc = &Blockchain{
			Chain:  []Block{createGenesisBlock()},
			height: 0,
		}
	}
}

// GetBlockchain 获取区块链实例
func GetBlockchain() *Blockchain {
	if bc == nil {
		InitBlockchain()
	}
	return bc
}

// createGenesisBlock 创建创世区块
func createGenesisBlock() Block {
	genesisData := BlockData{
		Type:        "system",
		EntityID:    "genesis",
		Action:      "init",
		Content:     map[string]interface{}{"message": "桥畔系统区块链初始化"},
		OperatorID:  "system",
		OperatorRole: "system",
	}

	genesis := Block{
		Index:        0,
		Timestamp:    time.Now(),
		Data:         genesisData,
		PreviousHash: "0",
		Nonce:        0,
	}
	genesis.Hash = calculateHash(genesis)
	return genesis
}

// calculateHash 计算区块哈希
func calculateHash(block Block) string {
	data := fmt.Sprintf("%d%s%s%s%d",
		block.Index,
		block.Timestamp.Format(time.RFC3339),
		block.Data.toString(),
		block.PreviousHash,
		block.Nonce,
	)
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// toString BlockData 转换为字符串
func (bd BlockData) toString() string {
	bytes, _ := json.Marshal(bd)
	return string(bytes)
}

// AddBlock 添加新区块
func (bc *Blockchain) AddBlock(data BlockData) (string, error) {
	previousBlock := bc.Chain[len(bc.Chain)-1]
	newBlock := Block{
		Index:        int64(len(bc.Chain)),
		Timestamp:    time.Now(),
		Data:         data,
		PreviousHash: previousBlock.Hash,
		Nonce:        0,
	}

	// 简单的 PoW（工作量证明）
	newBlock = proofOfWork(newBlock)
	newBlock.Hash = calculateHash(newBlock)

	// 验证区块
	if !isValidBlock(newBlock, previousBlock) {
		return "", fmt.Errorf("无效的区块")
	}

	bc.Chain = append(bc.Chain, newBlock)
	bc.height++
	return newBlock.Hash, nil
}

// proofOfWork 简单的工作量证明（PoW）
func proofOfWork(block Block) Block {
	target := "0000" // 前4位为0
	for {
		hash := calculateHash(block)
		if hash[:4] == target {
			break
		}
		block.Nonce++
	}
	return block
}

// isValidBlock 验证区块
func isValidBlock(newBlock, previousBlock Block) bool {
	if newBlock.Index != previousBlock.Index+1 {
		return false
	}
	if newBlock.PreviousHash != previousBlock.Hash {
		return false
	}
	if calculateHash(newBlock) != newBlock.Hash {
		return false
	}
	return true
}

// ValidateChain 验证整个链
func (bc *Blockchain) ValidateChain() bool {
	for i := 1; i < len(bc.Chain); i++ {
		currentBlock := bc.Chain[i]
		previousBlock := bc.Chain[i-1]

		if !isValidBlock(currentBlock, previousBlock) {
			return false
		}
	}
	return true
}

// GetBlockByHash 根据哈希获取区块
func (bc *Blockchain) GetBlockByHash(hash string) *Block {
	for i := range bc.Chain {
		if bc.Chain[i].Hash == hash {
			return &bc.Chain[i]
		}
	}
	return nil
}

// GetBlocksByEntityID 根据实体ID获取所有相关区块
func (bc *Blockchain) GetBlocksByEntityID(entityID string) []Block {
	var blocks []Block
	for i := range bc.Chain {
		if bc.Chain[i].Data.EntityID == entityID {
			blocks = append(blocks, bc.Chain[i])
		}
	}
	return blocks
}

// GetLatestBlock 获取最新区块
func (bc *Blockchain) GetLatestBlock() Block {
	return bc.Chain[len(bc.Chain)-1]
}

// GetHeight 获取区块链高度
func (bc *Blockchain) GetHeight() int64 {
	return int64(len(bc.Chain))
}

