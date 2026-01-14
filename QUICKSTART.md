# 快速开始指南

## 1. 安装 Go

确保已安装 Go 1.21 或更高版本：

```bash
go version
```

## 2. 安装依赖

```bash
cd backend
go mod download
```

## 3. 配置环境变量（可选）

项目默认使用 SQLite 数据库，无需额外配置。如需使用 PostgreSQL，请复制并编辑 `.env` 文件：

```bash
cp .env.example .env
# 编辑 .env 文件
```

## 4. 启动服务

### 方式一：直接运行

```bash
go run main.go
```

### 方式二：使用 Makefile

```bash
make run
```

### 方式三：使用启动脚本

```bash
./scripts/start.sh
```

## 5. 测试接口

服务启动后，默认运行在 `http://localhost:8081`

### 健康检查

```bash
curl http://localhost:8081/health
```

### 登录测试

```bash
curl -X POST http://localhost:8081/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123"
  }'
```

### 获取用户信息（需要 token）

```bash
# 先登录获取 token
TOKEN=$(curl -s -X POST http://localhost:8081/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}' | jq -r '.data.token')

# 使用 token 获取用户信息
curl http://localhost:8081/api/user/info \
  -H "Authorization: Bearer $TOKEN"
```

## 默认账户

- **用户名**: `admin`
- **密码**: `admin123`
- **角色**: `admin`

首次运行会自动创建此账户。

## 常见问题

### 端口被占用

修改 `.env` 文件中的 `SERVER_PORT` 或直接修改 `config/config.go` 中的默认端口。

### 数据库连接失败

- SQLite: 确保 `data/` 目录有写权限
- PostgreSQL: 检查数据库服务是否运行，用户名密码是否正确

### 编译错误

确保 Go 版本 >= 1.21：

```bash
go version
```

如果版本过低，请升级 Go：https://golang.org/dl/

