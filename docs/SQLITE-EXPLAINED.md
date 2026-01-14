# SQLite 在 Go 项目中的使用说明

## 为什么不需要单独安装 SQLite？

在 Go 项目中使用 SQLite 时，**不需要单独下载和安装 SQLite**，原因如下：

## 1. SQLite 的集成方式

### 1.1 依赖链

```
你的项目
  └── gorm.io/driver/sqlite (Go 驱动)
      └── github.com/mattn/go-sqlite3 (CGO 绑定)
          └── SQLite C 库 (编译时链接)
```

### 1.2 关键依赖包

查看 `go.mod` 文件：

```go
require (
    gorm.io/driver/sqlite v1.5.4  // GORM 的 SQLite 驱动
)

// 间接依赖
github.com/mattn/go-sqlite3 v1.14.17  // SQLite 的 CGO 绑定
```

## 2. 下载和安装过程

### 2.1 依赖下载

当你运行 `go mod download` 或 `go mod tidy` 时：

```bash
go mod download
```

Go 会自动下载以下内容：

1. **`gorm.io/driver/sqlite`** - GORM 的 SQLite 驱动（纯 Go 代码）
2. **`github.com/mattn/go-sqlite3`** - SQLite 的 CGO 绑定（需要 C 编译器）

### 2.2 SQLite C 库的获取

`github.com/mattn/go-sqlite3` 包在**编译时**会：

1. **自动下载 SQLite 源码**（如果未找到预编译版本）
2. **编译 SQLite C 库**（需要 C 编译器：gcc/clang）
3. **链接到你的 Go 程序**中

### 2.3 编译过程

```bash
go build main.go
```

编译时会执行：

```
1. 检查系统是否有 SQLite 库
   ├── 有 → 直接链接
   └── 无 → 下载 SQLite 源码并编译

2. 编译 go-sqlite3 (CGO)
   └── 链接 SQLite C 库

3. 编译你的 Go 程序
   └── 链接 go-sqlite3
```

## 3. 为什么可以直接使用？

### 3.1 嵌入式数据库

SQLite 是一个**嵌入式数据库**，特点：

- ✅ **无服务器进程**：不需要像 MySQL/PostgreSQL 那样启动服务
- ✅ **单文件存储**：数据库就是一个 `.db` 文件
- ✅ **零配置**：不需要配置文件、用户权限等

### 3.2 代码示例

```go
// database/database.go
import (
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

func InitDB() {
    // 直接打开文件，如果不存在会自动创建
    dialector := sqlite.Open("./data/qiaopan.db")
    
    DB, err := gorm.Open(dialector, &gorm.Config{})
    // ...
}
```

**关键点**：
- `sqlite.Open()` 只需要一个文件路径
- 如果文件不存在，SQLite 会自动创建
- 不需要先创建数据库或表结构

### 3.3 自动迁移

```go
// 自动创建表结构
DB.AutoMigrate(
    &models.User{},
    &models.Contract{},
    &models.Product{},
)
```

GORM 会根据模型定义自动创建表，无需手动执行 SQL。

## 4. 系统要求

### 4.1 必需工具

虽然不需要手动安装 SQLite，但需要：

1. **C 编译器**（用于编译 SQLite）
   - macOS: Xcode Command Line Tools (`xcode-select --install`)
   - Linux: `gcc` 或 `clang`
   - Windows: MinGW 或 TDM-GCC

2. **Go 1.16+**（支持 CGO）

### 4.2 检查 C 编译器

```bash
# macOS/Linux
gcc --version
# 或
clang --version

# 如果没有，macOS 安装：
xcode-select --install
```

## 5. 编译时可能的问题

### 5.1 缺少 C 编译器

**错误信息**：
```
# github.com/mattn/go-sqlite3
exec: "gcc": executable file not found in $PATH
```

**解决方法**：
```bash
# macOS
xcode-select --install

# Ubuntu/Debian
sudo apt-get install build-essential

# CentOS/RHEL
sudo yum install gcc
```

### 5.2 CGO 被禁用

**错误信息**：
```
CGO_ENABLED=0 go build
# 会失败，因为 go-sqlite3 需要 CGO
```

**解决方法**：
```bash
# 确保 CGO 启用（默认是启用的）
CGO_ENABLED=1 go build
```

## 6. 数据库文件位置

### 6.1 配置文件

```go
// config/config.go
DB: DBConfig{
    Type: "sqlite",
    File: "./data/qiaopan.db",  // 数据库文件路径
}
```

### 6.2 文件创建

```go
// database/database.go
dir := filepath.Dir(cfg.File)
os.MkdirAll(dir, 0755)  // 确保目录存在
dialector := sqlite.Open(cfg.File)  // 打开/创建数据库文件
```

**首次运行**：
- 如果 `./data/qiaopan.db` 不存在，SQLite 会自动创建
- 文件大小初始为 0 字节，随着数据增加而增长

## 7. 与 PostgreSQL 的对比

| 特性 | SQLite | PostgreSQL |
|------|--------|------------|
| **安装** | 编译时自动集成 | 需要单独安装服务 |
| **配置** | 零配置 | 需要配置文件 |
| **启动** | 无需启动 | 需要启动服务 |
| **文件** | 单文件 `.db` | 多个数据文件 |
| **适用场景** | 开发、小型项目 | 生产、大型项目 |

## 8. 总结

### 为什么可以直接使用？

1. ✅ **SQLite 是嵌入式数据库**：编译到程序中，无需单独安装
2. ✅ **Go 依赖管理**：`go mod` 自动下载和编译所需组件
3. ✅ **CGO 自动处理**：编译时自动链接 SQLite C 库
4. ✅ **零配置启动**：只需指定文件路径即可使用

### 实际使用流程

```bash
# 1. 安装依赖（自动下载 SQLite 相关包）
go mod download

# 2. 编译（自动编译 SQLite C 库并链接）
go build main.go

# 3. 运行（直接使用，无需启动数据库服务）
./qiaopan
```

### 数据库文件

- **位置**: `./data/qiaopan.db`
- **创建**: 首次运行时自动创建
- **备份**: 直接复制 `.db` 文件即可
- **迁移**: 可以轻松切换到 PostgreSQL（修改配置即可）

## 9. 进阶：查看实际使用的 SQLite 版本

```go
import "database/sql"
import _ "github.com/mattn/go-sqlite3"

db, _ := sql.Open("sqlite3", ":memory:")
var version string
db.QueryRow("SELECT sqlite_version()").Scan(&version)
fmt.Println("SQLite version:", version)
```

## 10. 参考资源

- [SQLite 官网](https://www.sqlite.org/)
- [go-sqlite3 文档](https://github.com/mattn/go-sqlite3)
- [GORM SQLite 驱动](https://gorm.io/docs/connecting_to_the_database.html#SQLite)

