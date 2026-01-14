package blockchain

import (
	"fmt"
	"qiaopan/backend/models"
	"time"
)

// SmartContract 智能合约接口
type SmartContract interface {
	Execute() error
	Verify() bool
}

// ProductionContract 生产合约智能合约
type ProductionContract struct {
	Contract   *models.Contract
	Blockchain *Blockchain
}

// Execute 执行生产合约
func (pc *ProductionContract) Execute() error {
	// 检查合约状态
	if pc.Contract.Status != models.StatusActive {
		return fmt.Errorf("合约状态不是活跃状态，无法执行")
	}

	// 检查交货日期
	if time.Now().After(pc.Contract.LatestDeliveryDate) {
		// 超期未交货，自动触发违约金
		return pc.penaltyForDelay()
	}

	return nil
}

// penaltyForDelay 延迟交货违约金
func (pc *ProductionContract) penaltyForDelay() error {
	// 计算违约金
	penalty := pc.Contract.Price * pc.Contract.PenaltyRate / 100

	// 更新合约状态
	pc.Contract.Status = models.StatusDisputed

	// 记录到区块链
	service := NewBlockchainService()
	_, err := service.UpdateContractStatus(
		pc.Contract.ID,
		models.StatusActive,
		models.StatusDisputed,
		"smart_contract",
		"system",
	)

	if err != nil {
		return fmt.Errorf("记录违约金到区块链失败: %v", err)
	}

	// 这里应该触发实际的资金转移或通知
	// 在实际系统中，可以通过支付网关或钱包服务实现

	return fmt.Errorf("合约已超期，违约金: %.2f", penalty)
}

// Verify 验证合约
func (pc *ProductionContract) Verify() bool {
	// 验证区块链中的合约记录
	if pc.Contract.BlockchainHash == "" {
		return false
	}

	service := NewBlockchainService()
	valid, _ := service.VerifyData(pc.Contract.BlockchainHash)
	return valid
}

// PurchaseContract 采购合约智能合约
type PurchaseContract struct {
	Contract   *models.Contract
	Blockchain *Blockchain
}

// Execute 执行采购合约
func (pc *PurchaseContract) Execute() error {
	// 检查合约状态
	if pc.Contract.Status != models.StatusActive {
		return fmt.Errorf("合约状态不是活跃状态，无法执行")
	}

	// 检查是否已到期
	if time.Now().After(pc.Contract.LatestDeliveryDate) {
		// 可以触发自动取消或延期逻辑
		return nil
	}

	return nil
}

// Verify 验证合约
func (pc *PurchaseContract) Verify() bool {
	if pc.Contract.BlockchainHash == "" {
		return false
	}

	service := NewBlockchainService()
	valid, _ := service.VerifyData(pc.Contract.BlockchainHash)
	return valid
}

// AutoExecutionService 自动执行服务
type AutoExecutionService struct {
	blockchain *Blockchain
}

// NewAutoExecutionService 创建自动执行服务
func NewAutoExecutionService() *AutoExecutionService {
	return &AutoExecutionService{
		blockchain: GetBlockchain(),
	}
}

// CheckAndExecuteContracts 检查并执行合约
func (aes *AutoExecutionService) CheckAndExecuteContracts(contracts []models.Contract) error {
	for i := range contracts {
		contract := &contracts[i]

		// 根据合约类型创建智能合约
		var smartContract SmartContract
		switch contract.Type {
		case models.TypeProduction:
			smartContract = &ProductionContract{
				Contract:   contract,
				Blockchain: aes.blockchain,
			}
		case models.TypePurchase:
			smartContract = &PurchaseContract{
				Contract:   contract,
				Blockchain: aes.blockchain,
			}
		default:
			continue
		}

		// 验证合约
		if !smartContract.Verify() {
			continue // 跳过未验证的合约
		}

		// 执行合约
		if err := smartContract.Execute(); err != nil {
			// 记录执行错误（实际应用中应该记录日志）
			fmt.Printf("合约 %s 执行失败: %v\n", contract.ID, err)
		}
	}

	return nil
}

