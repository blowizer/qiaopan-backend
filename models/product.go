package models

import (
	"time"

	"gorm.io/gorm"
)

type ProductStatus string

const (
	ProductStatusPending   ProductStatus = "pending"
	ProductStatusAvailable ProductStatus = "available"
	ProductStatusSold      ProductStatus = "sold"
	ProductStatusDelivered ProductStatus = "delivered"
)

type QualityGrade string

const (
	GradeA QualityGrade = "A"
	GradeB QualityGrade = "B"
	GradeC QualityGrade = "C"
)

type Product struct {
	ID             string        `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Name           string        `gorm:"type:varchar(100);not null" json:"name"`
	Category       string        `gorm:"type:varchar(50)" json:"category"`
	Quantity       float64       `gorm:"type:decimal(10,2);not null" json:"quantity"`
	Unit           string        `gorm:"type:varchar(20)" json:"unit"`
	Price          float64       `gorm:"type:decimal(10,2);not null" json:"price"`
	Status         ProductStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	ProducerID     string        `gorm:"type:varchar(36);index;not null" json:"producerId"`
	ProducerName   string        `gorm:"type:varchar(100)" json:"producerName"`
	QualityGrade   QualityGrade  `gorm:"type:varchar(1);default:'B'" json:"qualityGrade"`
	Images         string        `gorm:"type:text" json:"-"` // JSON 字符串存储
	Description    string        `gorm:"type:text" json:"description"`
	BlockchainHash string        `gorm:"type:varchar(255)" json:"blockchainHash"`
	Country        string        `gorm:"type:varchar(50)" json:"-"`
	Province       string        `gorm:"type:varchar(50)" json:"-"`
	City           string        `gorm:"type:varchar(50)" json:"-"`
	District       string        `gorm:"type:varchar(50)" json:"-"`
	Town           string        `gorm:"type:varchar(50)" json:"-"`
	Village        string        `gorm:"type:varchar(50)" json:"-"`
	DeliveryDate   *time.Time    `gorm:"type:datetime" json:"deliveryDate"`
	CreatedAt      time.Time     `json:"createdAt"`
	UpdatedAt      time.Time     `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

