package models

import (
	"time"

	"gorm.io/gorm"
)

type UserRole string

const (
	RoleProducer UserRole = "producer"
	RoleConsumer UserRole = "consumer"
	RoleAdmin    UserRole = "admin"
	RoleVisitor  UserRole = "visitor"
)

type User struct {
	ID          string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Username    string    `gorm:"uniqueIndex;type:varchar(50);not null" json:"username"`
	Password    string    `gorm:"type:varchar(255);not null" json:"-"` // 不返回密码
	Nickname    string    `gorm:"type:varchar(100)" json:"nickname"`
	Avatar      string    `gorm:"type:varchar(255)" json:"avatar"`
	Role        UserRole  `gorm:"type:varchar(20);not null;default:'visitor'" json:"role"`
	Phone       string    `gorm:"type:varchar(20)" json:"phone"`
	Email       string    `gorm:"type:varchar(100)" json:"email"`
	CreditScore int       `gorm:"default:100" json:"creditScore"`
	Reputation  int       `gorm:"default:0" json:"reputation"`
	Country     string    `gorm:"type:varchar(50)" json:"-"`
	Province    string    `gorm:"type:varchar(50)" json:"-"`
	City        string    `gorm:"type:varchar(50)" json:"-"`
	District    string    `gorm:"type:varchar(50)" json:"-"`
	Town        string    `gorm:"type:varchar(50)" json:"-"`
	Village     string    `gorm:"type:varchar(50)" json:"-"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (u *User) ToUserInfo() map[string]interface{} {
	location := map[string]interface{}{}
	if u.Country != "" {
		location["country"] = u.Country
		location["province"] = u.Province
		location["city"] = u.City
		location["district"] = u.District
		if u.Town != "" {
			location["town"] = u.Town
		}
		if u.Village != "" {
			location["village"] = u.Village
		}
	}

	result := map[string]interface{}{
		"id":          u.ID,
		"username":    u.Username,
		"nickname":    u.Nickname,
		"role":        u.Role,
		"creditScore": u.CreditScore,
		"reputation":  u.Reputation,
		"createdAt":   u.CreatedAt,
	}

	if u.Avatar != "" {
		result["avatar"] = u.Avatar
	}
	if u.Phone != "" {
		result["phone"] = u.Phone
	}
	if u.Email != "" {
		result["email"] = u.Email
	}
	if len(location) > 0 {
		result["location"] = location
	}

	return result
}

