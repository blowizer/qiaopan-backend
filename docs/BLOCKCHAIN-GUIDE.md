# 桥畔系统区块链技术使用指南

## 概述

桥畔系统使用区块链技术实现农产品产销数据的不可篡改存证、智能合约自动执行和全链溯源功能。

## 技术选型

### 当前实现（MVP 阶段）

**轻量级哈希链实现**
- ✅ 基于 Go 实现的简单区块链
- ✅ SHA-256 哈希算法
- ✅ 工作量证明（PoW）机制
- ✅ 数据完整性验证
- ✅ 零外部依赖，易于部署

**特点：**
- 单节点运行（适合 MVP）
- 所有数据存储在内存中（重启后重置）
- 适合开发和测试环境

### 生产环境建议

**方案一：联盟链（推荐）**
- **Hyperledger Fabric** - 企业级联盟链
- **FISCO BCOS** - 国产联盟链框架
- 适合多组织协作场景

**方案二：公链**
- **Ethereum** - 使用智能合约
- **BSC (Binance Smart Chain)** - 低 Gas 费用
- 适合公开透明的场景

**方案三：混合方案**
- 关键数据上链（如合约、质检报告）
- 其他数据存储在传统数据库
- 降低成本和复杂性

## 架构设计

### 区块链服务层

```
后端应用
  ├── 区块链服务 (blockchain/)
  │   ├── blockchain.go      # 核心区块链实现
  │   ├── service.go         # 业务服务层
  │   └── smart_contract.go  # 智能合约逻辑
  │
  └── 数据模型 (models/)
      ├── Contract (包含 BlockchainHash)
      └── Product (包含 BlockchainHash)
```

### 数据流转

```
1. 业务操作（创建合约、产品交割等）
   ↓
2. 生成区块数据 (BlockData)
   ↓
3. 计算哈希并添加到链 (AddBlock)
   ↓
4. 返回区块哈希 (BlockchainHash)
   ↓
5. 存储哈希到数据库
   ↓
6. 后续可验证和溯源
```

## 核心功能

### 1. 数据存证

#### 1.1 合约存证

```go
// 创建合约时自动上链
service := blockchain.NewBlockchainService()
hash, err := service.StoreContract(contract, userID, userRole)
if err != nil {
    // 处理错误
}
contract.BlockchainHash = hash
// 保存到数据库
```

#### 1.2 产品存证

```go
// 创建产品时上链
hash, err := service.StoreProduct(product, userID, userRole)
product.BlockchainHash = hash
```

#### 1.3 交割存证

```go
// 产品交割时记录
hash, err := service.StoreDelivery(
    productID,
    contractID,
    actualYield,
    userID,
    userRole,
)
```

#### 1.4 质检存证

```go
// 质检报告上链
report := map[string]interface{}{
    "institution": "XX质检中心",
    "result": "合格",
    "grade": "A",
}
hash, err := service.StoreQualityCheck(
    productID,
    models.GradeA,
    report,
    userID,
    userRole,
)
```

### 2. 智能合约

#### 2.1 合约类型

**生产合约智能合约**
- 自动检查交货日期
- 超期自动触发违约金
- 状态自动更新

**采购合约智能合约**
- 自动检查交付状态
- 自动执行付款逻辑

#### 2.2 自动执行

```go
// 定期检查并执行合约
service := blockchain.NewAutoExecutionService()
err := service.CheckAndExecuteContracts(contracts)
```

### 3. 溯源查询

#### 3.1 API 接口

```bash
# 获取产品的完整溯源链
GET /api/blockchain/traceability/:id
Authorization: Bearer <token>
```

**响应示例：**
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "index": 1,
      "timestamp": "2024-01-01T10:00:00Z",
      "data": {
        "type": "contract",
        "action": "create",
        "content": {
          "productName": "有机辣椒",
          "quantity": 5000
        }
      },
      "hash": "0x1234..."
    },
    {
      "index": 2,
      "timestamp": "2024-01-10T14:30:00Z",
      "data": {
        "type": "delivery",
        "action": "deliver",
        "content": {
          "actualYield": 5200
        }
      },
      "hash": "0x5678..."
    }
  ]
}
```

#### 3.2 验证哈希

```bash
# 验证数据是否在链上
GET /api/blockchain/verify/:hash
```

### 4. 区块链信息

```bash
# 获取区块链状态
GET /api/blockchain/info
```

## 使用示例

### 完整的合约创建流程

```go
// 1. 创建合约
contract := &models.Contract{
    ID:            generateID(),
    Type:          models.TypeProduction,
    ProductName:   "有机辣椒",
    // ... 其他字段
}

// 2. 保存到数据库
db.Create(contract)

// 3. 存证到区块链
service := blockchain.NewBlockchainService()
hash, err := service.StoreContract(
    contract,
    currentUser.ID,
    string(currentUser.Role),
)
if err != nil {
    log.Printf("上链失败: %v", err)
    // 可以选择重试或记录错误
}

// 4. 更新合约的区块链哈希
contract.BlockchainHash = hash
db.Save(contract)
```

### 合约状态更新

```go
// 更新合约状态
oldStatus := contract.Status
contract.Status = models.StatusCompleted

// 更新到区块链
hash, err := service.UpdateContractStatus(
    contract.ID,
    oldStatus,
    contract.Status,
    userID,
    userRole,
)
contract.BlockchainHash = hash
db.Save(contract)
```

## 数据结构

### Block (区块)

```go
type Block struct {
    Index        int64          // 区块索引
    Timestamp    time.Time      // 时间戳
    Data         BlockData      // 区块数据
    PreviousHash string         // 前一区块哈希
    Hash         string         // 当前区块哈希
    Nonce        int64          // 随机数（用于 PoW）
}
```

### BlockData (区块数据)

```go
type BlockData struct {
    Type        string                 // 类型：contract, product, delivery, quality_check
    EntityID    string                 // 实体ID
    Action      string                 // 操作：create, update, deliver, check
    Content     map[string]interface{} // 具体内容
    OperatorID  string                 // 操作者ID
    OperatorRole string                // 操作者角色
}
```

## 安全机制

### 1. 哈希链

- 每个区块包含前一区块的哈希
- 任何数据修改都会导致后续所有区块哈希改变
- 确保数据不可篡改

### 2. 工作量证明 (PoW)

- 简单的 PoW 机制（前4位为0）
- 防止恶意篡改
- 增加攻击成本

### 3. 数据验证

```go
// 验证链的完整性
isValid := blockchain.ValidateChain()

// 验证特定区块
block := blockchain.GetBlockByHash(hash)
if block != nil {
    // 数据存在且有效
}
```

## 性能优化

### 当前实现限制

- ⚠️ 数据存储在内存中（重启后丢失）
- ⚠️ 单节点运行
- ⚠️ 简单的 PoW 机制

### 生产环境优化建议

1. **持久化存储**
   - 将区块链数据存储到文件或数据库
   - 支持数据恢复

2. **分片存储**
   - 只存储关键数据到链上
   - 其他数据存储哈希

3. **优化 PoW**
   - 根据实际需求调整难度
   - 考虑使用 PoS（权益证明）或 DPoS（委托权益证明）

4. **多节点支持**
   - 实现节点间同步
   - 共识机制

## 升级到生产级区块链

### 方案一：Hyperledger Fabric

```go
// 使用 Fabric SDK
import (
    "github.com/hyperledger/fabric-sdk-go/pkg/core/config"
    "github.com/hyperledger/fabric-sdk-go/pkg/gateway"
)

// 初始化网关
gw, err := gateway.Connect(/* ... */)

// 获取网络和合约
network, err := gw.GetNetwork("mychannel")
contract := network.GetContract("qiaopan")
```

### 方案二：Ethereum (go-ethereum)

```go
import (
    "github.com/ethereum/go-ethereum/ethclient"
)

// 连接到以太坊节点
client, err := ethclient.Dial("https://mainnet.infura.io/v3/YOUR_PROJECT_ID")

// 部署智能合约
// 使用 Solidity 编写合约，然后部署
```

## 最佳实践

### 1. 数据上链策略

**应该上链：**
- ✅ 合约创建和状态变更
- ✅ 产品交割记录
- ✅ 质检报告
- ✅ 信用评分变更

**不需要上链：**
- ❌ 用户基本信息
- ❌ 大量图片/文件（存储哈希即可）
- ❌ 实时统计数据

### 2. 错误处理

```go
hash, err := service.StoreContract(...)
if err != nil {
    // 记录错误日志
    log.Printf("上链失败: %v", err)
    
    // 可以选择：
    // 1. 重试机制
    // 2. 异步队列
    // 3. 降级方案（先存数据库，稍后上链）
}
```

### 3. 监控和日志

```go
// 记录关键操作
log.Printf("合约 %s 已上链，哈希: %s", contract.ID, hash)

// 监控区块链高度
height := blockchain.GetHeight()
metrics.RecordBlockchainHeight(height)
```

## 常见问题

### Q1: 数据丢失怎么办？

A: 当前实现数据在内存中，重启会丢失。生产环境需要：
- 持久化存储到文件
- 定期备份
- 多节点冗余

### Q2: 性能如何？

A: 当前实现适合小规模使用。生产环境建议：
- 使用成熟的区块链框架
- 只存储关键数据
- 批量处理

### Q3: 如何迁移到其他区块链？

A: 
1. 保持接口一致（service.go）
2. 实现新的区块链适配器
3. 逐步迁移数据

## 相关文档

- [区块链核心实现](./../blockchain/blockchain.go)
- [智能合约实现](./../blockchain/smart_contract.go)
- [API 接口文档](./../README.md)

## 参考资源

- [Hyperledger Fabric](https://hyperledger-fabric.readthedocs.io/)
- [FISCO BCOS](https://fisco-bcos-documentation.readthedocs.io/)
- [Ethereum 开发文档](https://ethereum.org/developers/)
- [区块链原理](https://bitcoin.org/bitcoin.pdf)

