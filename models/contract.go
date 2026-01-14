package models

import (
	"time"

	"gorm.io/gorm"
)

type ContractStatus string

const (
	StatusPending   ContractStatus = "pending"
	StatusActive    ContractStatus = "active"
	StatusCompleted ContractStatus = "completed"
	StatusCancelled ContractStatus = "cancelled"
	StatusDisputed  ContractStatus = "disputed"
)

type ContractType string

const (
	TypeProduction ContractType = "production"
	TypePurchase   ContractType = "purchase"
)

type Contract struct {
	ID               string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Type             ContractType   `gorm:"type:varchar(20);not null" json:"type"`
	ProducerID       string         `gorm:"type:varchar(36);index" json:"producerId"`
	ConsumerID       string         `gorm:"type:varchar(36);index" json:"consumerId"`
	ProductName      string         `gorm:"type:varchar(100);not null" json:"productName"`
	ProductCategory  string         `gorm:"type:varchar(50)" json:"productCategory"`
	EstimatedYield   float64        `gorm:"type:decimal(10,2)" json:"estimatedYield"`
	ActualYield      float64        `gorm:"type:decimal(10,2)" json:"actualYield"`
	Quantity         float64        `gorm:"type:decimal(10,2)" json:"quantity"`
	Unit             string         `gorm:"type:varchar(20)" json:"unit"`
	LatestDeliveryDate time.Time    `gorm:"type:datetime" json:"latestDeliveryDate"`
	QualityStandard   string        `gorm:"type:text" json:"qualityStandard"`
	PenaltyRate       float64       `gorm:"type:decimal(5,2);default:0" json:"penaltyRate"`
	PriceFormula      string        `gorm:"type:varchar(20);default:'fixed'" json:"priceFormula"`
	Price             float64        `gorm:"type:decimal(10,2)" json:"price"`
	Status            ContractStatus `gorm:"type:varchar(20);default:'pending'" json:"status"`
	Country           string         `gorm:"type:varchar(50)" json:"-"`
	Province          string         `gorm:"type:varchar(50)" json:"-"`
	City              string         `gorm:"type:varchar(50)" json:"-"`
	District          string         `gorm:"type:varchar(50)" json:"-"`
	Town              string         `gorm:"type:varchar(50)" json:"-"`
	Village           string         `gorm:"type:varchar(50)" json:"-"`
	BlockchainHash    string         `gorm:"type:varchar(255)" json:"blockchainHash"`
	CreatedAt         time.Time      `json:"createdAt"`
	UpdatedAt         time.Time      `json:"updatedAt"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

