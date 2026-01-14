package database

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"qiaopan/backend/config"
	"qiaopan/backend/models"
	"qiaopan/backend/utils"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() {
	var err error
	var dialector gorm.Dialector

	cfg := config.Config.DB

	switch cfg.Type {
	case "postgres":
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai",
			cfg.Host, cfg.User, cfg.Password, cfg.Name, cfg.Port)
		dialector = postgres.Open(dsn)
	case "sqlite":
		fallthrough
	default:
		// 确保目录存在
		dir := filepath.Dir(cfg.File)
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("创建数据库目录失败: %v", err)
		}
		dialector = sqlite.Open(cfg.File)
	}

	DB, err = gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	log.Println("数据库连接成功")

	// 自动迁移
	err = DB.AutoMigrate(
		&models.User{},
		&models.Contract{},
		&models.Product{},
	)
	if err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	log.Println("数据库迁移完成")

	// 初始化默认数据
	initDefaultData()
}

func initDefaultData() {
	// 检查是否已有管理员用户
	var adminCount int64
	DB.Model(&models.User{}).Where("role = ?", models.RoleAdmin).Count(&adminCount)

	if adminCount == 0 {
		// 创建默认管理员账户
		admin := &models.User{
			ID:          generateID(),
			Username:    "admin",
			Password:    hashPassword("admin123"), // 默认密码，生产环境应修改
			Nickname:    "系统管理员",
			Role:        models.RoleAdmin,
			CreditScore: 100,
			Reputation:  100,
		}
		if err := DB.Create(admin).Error; err != nil {
			log.Printf("创建默认管理员失败: %v", err)
		} else {
			log.Println("已创建默认管理员账户: admin / admin123")
		}
	}
}

func generateID() string {
	// 使用 UUID 生成 ID
	return utils.GenerateID()
}

func hashPassword(password string) string {
	// 使用 bcrypt 加密密码
	hashed, err := utils.HashPassword(password)
	if err != nil {
		log.Printf("密码加密失败: %v", err)
		return password // 失败时返回原密码（仅用于初始化）
	}
	return hashed
}

