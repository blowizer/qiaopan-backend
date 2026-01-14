# 桥畔系统后端 API

基于 Go + Gin + GORM 的后端服务。

## 功能特性

- ✅ JWT 认证
- ✅ 用户管理
- ✅ CORS 支持
- ✅ 数据库自动迁移
- ✅ 支持 SQLite 和 PostgreSQL

## 快速开始

### 1. 安装依赖

```bash
cd backend
go mod download
```

### 2. 配置环境变量

复制 `.env.example` 为 `.env` 并修改配置：

```bash
cp .env.example .env
```

### 3. 运行服务

```bash
go run main.go
```

或编译后运行：

```bash
go build -o qiaopan main.go
./qiaopan
```

服务默认运行在 `http://localhost:8081`

## API 接口

### 认证接口

#### 登录

```
POST /api/auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "admin123",
  "role": "admin"  // 可选: producer, consumer, admin
}
```

响应：

```json
{
  "code": 200,
  "message": "登录成功",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "userInfo": {
      "id": "...",
      "username": "admin",
      "nickname": "系统管理员",
      "role": "admin"
    }
  }
}
```

### 用户接口（需要认证）

#### 获取用户信息

```
GET /api/user/info
Authorization: Bearer <token>
```

#### 更新用户信息

```
PUT /api/user/info
Authorization: Bearer <token>
Content-Type: application/json

{
  "nickname": "新昵称",
  "phone": "13800138000",
  "email": "user@example.com",
  "location": {
    "country": "中国",
    "province": "四川省",
    "city": "成都市",
    "district": "锦江区"
  }
}
```

## 默认账户

- 用户名: `admin`
- 密码: `admin123`
- 角色: `admin`

首次运行会自动创建管理员账户。

## 数据库配置

### SQLite（默认）

无需额外配置，数据库文件会自动创建在 `data/qiaopan.db`

### PostgreSQL

修改 `.env` 文件：

```env
DB_TYPE=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=your_user
DB_PASSWORD=your_password
DB_NAME=qiaopan
```

## 项目结构

```
backend/
├── config/          # 配置管理
├── database/        # 数据库连接和迁移
├── handlers/        # 请求处理器
├── middleware/      # 中间件（认证、CORS等）
├── models/          # 数据模型
├── routes/          # 路由定义
├── utils/           # 工具函数
├── main.go          # 入口文件
├── go.mod           # Go 模块定义
└── README.md        # 说明文档
```

## 开发计划

- [ ] 合约管理接口
- [ ] 产品管理接口
- [ ] 订单管理接口
- [ ] 区块链溯源接口
- [ ] 文件上传接口
- [ ] 数据统计接口

## 技术栈

- **框架**: Gin
- **ORM**: GORM
- **数据库**: SQLite / PostgreSQL
- **认证**: JWT
- **密码加密**: bcrypt

## 许可证

MIT
