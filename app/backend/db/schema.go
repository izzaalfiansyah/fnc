package db

import (
	"time"
	"uuid"
)

type PaymentMethod string

const (
	PaymentMethodCash     PaymentMethod = "cash"
	PaymentMethodQris     PaymentMethod = "qris"
	PaymentMethodTransfer PaymentMethod = "transfer"
)

type PaymentStatus string

const (
	PaymentStatusPending  PaymentStatus = "pending"
	PaymentStatusPaid     PaymentStatus = "paid"
	PaymentStatusFailed   PaymentStatus = "failed"
	PaymentStatusCanceled PaymentStatus = "canceled"
	PaymentStatusRefunded PaymentStatus = "refunded"
)

type User struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;not null"`
	Email           string    `gorm:"unique;not null"`
	Password        string    `gorm:"unique;not null"`
	Name            string    `gorm:"not null"`
	EmailVerifiedAt time.Time `gorm:"column:emailVerifiedAt;type:timestamptz"`
	CreatedAt       time.Time `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt       time.Time `gorm:"column:updatedAt;autoUpdateTime"`
}

type Unit struct {
	ID     int `gorm:"primaryKey;not null;autoIncrement"`
	Name   string
	Symbol string
}

type Category struct {
	ID        int       `gorm:"primarykey;not null;autoIncrement"`
	Name      string    `gorm:"not null"`
	CreatedAt time.Time `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updatedAt;autoUpdateTime"`
}

type Product struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;not null;"`
	Name       string    `gorm:"not null"`
	Photo      string
	Stock      int     `gorm:"not null"`
	Price      float64 `gorm:"type:float8;not null"`
	CategoryID int     `gorm:"column:categoryIdforeignKey:Category;references:ID;constraint:onDelete:SET NULL"`
	Category   Category
	Units      []ProductUnit
	Stocks     []ProductStock
	CostPrice  float64   `gorm:"column:costPrice;type:float8;not null"`
	SellPrice  float64   `gorm:"column:sellPrice;type:float8;not null"`
	CreatedAt  time.Time `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt  time.Time `gorm:"column:updatedAt;autoUpdateTime"`
	DeletedAt  time.Time `gorm:"column:deletedAt"`
}

type ProductUnit struct {
	ID                int       `gorm:"primaryKey;not null;autoIncrement"`
	ProductID         uuid.UUID `gorm:"column:productId;not null;foreignKey:Product;references:ID;constraint:onDelete:CASCADE"`
	Product           Product
	UnitID            int `gorm:"column:unitID;foreignKey:Unit;references:ID;constraint:onDelete:SET NULL"`
	Unit              Unit
	IsBase            int       `gorm:"column:isBase;type:boolean;not null"`
	ConversionFactors float64   `gorm:"column:conversionFactors;type:float8;not null;default:1"`
	SellPrice         float64   `gorm:"column:sellPrice;type:float8;not null"`
	CreatedAt         time.Time `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt         time.Time `gorm:"column:updatedAt;autoUpdateTime"`
}

type ProductStock struct {
	ID        int       `gorm:"primaryKey;not null;autoIncrement"`
	ProductID uuid.UUID `gorm:"column:productId;not null;foreignKey:Product;references:ID;constraint:onDelete:CASCADE"`
	Product   Product
	CreatedAt time.Time `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updatedAt;autoUpdateTime"`
}

type Sale struct {
	ID            uuid.UUID     `gorm:"type:uuid;primaryKey;not null;"`
	InvoiceNumber string        `gorm:"column:invoiceNumber;not null;unique"`
	SaleDate      time.Time     `gorm:"column:saleDate;type:date;not null"`
	Subtotal      float64       `gorm:"type:float8;not null"`
	Discount      float64       `gorm:"type:float8;min:0;max:100;"`
	Tax           float64       `gorm:"type:float8"`
	Total         float64       `gorm:"type:float8;not null"`
	PaidAmount    float64       `gorm:"column:paidAmount;type:float8;not null"`
	ChangeAmount  float64       `gorm:"column:changeAmount;type:float8;not null"`
	PaymentMethod PaymentMethod `gorm:"column:paymentMethod"`
	PaymentStatus PaymentStatus `gorm:"column:paymentStatus"`
	Notes         string
	Items         []SaleItem
	CreatedAt     time.Time `gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt     time.Time `gorm:"column:updatedAt;autoUpdateTime"`
}

type SaleItem struct {
	ID           int       `gorm:"primaryKey;not null"`
	SaleID       uuid.UUID `gorm:"column:saleId;not null;foreignKey:Sale;references:ID;constraint:onDelete:CASCADE"`
	Sale         Sale
	ProductID    uuid.UUID `gorm:"column:productId;not null;foreignKey:Product;references:ID;constraint:onDelete:SET NULL"`
	Product      Product
	UnitID       int `gorm:"column:unitId;not null;foreignKey:ProductUnit;references:ID;constraint:onDelete:SET NULL"`
	Unit         ProductUnit
	Quantity     float64 `gorm:"type:float8;not null"`
	BaseQuantity float64 `gorm:"column:baseQuantity;type:float8;not null"`
	UnitPrice    float64 `gorm:"column:unitPrice;type:float8;not null"`
	Subtotal     float64 `gorm:"type:float8;not null"`
}
