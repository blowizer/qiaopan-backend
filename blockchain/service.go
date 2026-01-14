package blockchain

import (
	"fmt"
	"qiaopan/backend/models"
	"time"
)

// BlockchainService 区块链服务
type BlockchainService struct {
	blockchain *Blockchain
}

// NewBlockchainService 创建区块链服务
func NewBlockchainService() *BlockchainService {
	return &BlockchainService{
		blockchain: GetBlockchain(),
	}
}

// StoreContract 存储合约到区块链
func (s *BlockchainService) StoreContract(contract *models.Contract, operatorID, operatorRole string) (string, error) {
	data := BlockData{
		Type:        "contract",
		EntityID:    contract.ID,
		Action:      "create",
		Content: map[string]interface{}{
			"contractId":     contract.ID,
			"type":           string(contract.Type),
			"producerId":     contract.ProducerID,
			"consumerId":     contract.ConsumerID,
			"productName":    contract.ProductName,
			"productCategory": contract.ProductCategory,
			"quantity":       contract.Quantity,
			"estimatedYield": contract.EstimatedYield,
			"unit":           contract.Unit,
			"latestDeliveryDate": contract.LatestDeliveryDate.Format(time.RFC3339),
			"qualityStandard": contract.QualityStandard,
			"penaltyRate":    contract.PenaltyRate,
			"priceFormula":   contract.PriceFormula,
			"price":          contract.Price,
			"status":         string(contract.Status),
			"location": map[string]interface{}{
				"country":  contract.Country,
				"province": contract.Province,
				"city":     contract.City,
				"district": contract.District,
				"town":     contract.Town,
				"village":  contract.Village,
			},
		},
		OperatorID:   operatorID,
		OperatorRole: operatorRole,
	}

	hash, err := s.blockchain.AddBlock(data)
	if err != nil {
		return "", err
	}

	return hash, nil
}

// UpdateContractStatus 更新合约状态到区块链
func (s *BlockchainService) UpdateContractStatus(contractID string, oldStatus, newStatus models.ContractStatus, operatorID, operatorRole string) (string, error) {
	data := BlockData{
		Type:     "contract",
		EntityID: contractID,
		Action:   "update_status",
		Content: map[string]interface{}{
			"contractId": contractID,
			"oldStatus":  string(oldStatus),
			"newStatus":  string(newStatus),
			"timestamp":  time.Now().Format(time.RFC3339),
		},
		OperatorID:   operatorID,
		OperatorRole: operatorRole,
	}

	hash, err := s.blockchain.AddBlock(data)
	if err != nil {
		return "", err
	}

	return hash, nil
}

// StoreProduct 存储产品到区块链
func (s *BlockchainService) StoreProduct(product *models.Product, operatorID, operatorRole string) (string, error) {
	data := BlockData{
		Type:     "product",
		EntityID: product.ID,
		Action:   "create",
		Content: map[string]interface{}{
			"productId":    product.ID,
			"name":         product.Name,
			"category":     product.Category,
			"quantity":     product.Quantity,
			"unit":         product.Unit,
			"price":        product.Price,
			"status":       string(product.Status),
			"producerId":   product.ProducerID,
			"producerName": product.ProducerName,
			"qualityGrade": string(product.QualityGrade),
			"description":  product.Description,
			"location": map[string]interface{}{
				"country":  product.Country,
				"province": product.Province,
				"city":     product.City,
				"district": product.District,
				"town":     product.Town,
				"village":  product.Village,
			},
		},
		OperatorID:   operatorID,
		OperatorRole: operatorRole,
	}

	hash, err := s.blockchain.AddBlock(data)
	if err != nil {
		return "", err
	}

	return hash, nil
}

// StoreDelivery 存储产品交割到区块链
func (s *BlockchainService) StoreDelivery(productID, contractID string, actualYield float64, operatorID, operatorRole string) (string, error) {
	data := BlockData{
		Type:     "delivery",
		EntityID: productID,
		Action:   "deliver",
		Content: map[string]interface{}{
			"productId":   productID,
			"contractId":  contractID,
			"actualYield": actualYield,
			"timestamp":   time.Now().Format(time.RFC3339),
		},
		OperatorID:   operatorID,
		OperatorRole: operatorRole,
	}

	hash, err := s.blockchain.AddBlock(data)
	if err != nil {
		return "", err
	}

	return hash, nil
}

// StoreQualityCheck 存储质检报告到区块链
func (s *BlockchainService) StoreQualityCheck(productID string, qualityGrade models.QualityGrade, report map[string]interface{}, operatorID, operatorRole string) (string, error) {
	data := BlockData{
		Type:     "quality_check",
		EntityID: productID,
		Action:   "check",
		Content: map[string]interface{}{
			"productId":    productID,
			"qualityGrade": string(qualityGrade),
			"report":       report,
			"timestamp":    time.Now().Format(time.RFC3339),
		},
		OperatorID:   operatorID,
		OperatorRole: operatorRole,
	}

	hash, err := s.blockchain.AddBlock(data)
	if err != nil {
		return "", err
	}

	return hash, nil
}

// GetTraceability 获取溯源信息
func (s *BlockchainService) GetTraceability(entityID string) ([]Block, error) {
	blocks := s.blockchain.GetBlocksByEntityID(entityID)
	if len(blocks) == 0 {
		return nil, fmt.Errorf("未找到实体 %s 的区块链记录", entityID)
	}
	return blocks, nil
}

// VerifyData 验证数据是否在区块链上
func (s *BlockchainService) VerifyData(hash string) (bool, *Block) {
	block := s.blockchain.GetBlockByHash(hash)
	if block == nil {
		return false, nil
	}

	// 验证链的完整性
	if !s.blockchain.ValidateChain() {
		return false, nil
	}

	return true, block
}

