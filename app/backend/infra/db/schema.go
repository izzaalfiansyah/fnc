package db

import (
	"time"
	"uuid"

	"gorm.io/gorm"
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

type DeliveryMethod string

const (
	DeliveryMethodPickup   DeliveryMethod = "pickup"
	DeliveryMethodDelivery DeliveryMethod = "delivery"
)

type StockMovementType string

const (
	StockMovementPurchase   StockMovementType = "purchase"
	StockMovementSale       StockMovementType = "sale"
	StockMovementAdjustment StockMovementType = "adjustment"
	StockMovementReturn     StockMovementType = "return"
	StockMovementInitial    StockMovementType = "initial"
)

type User struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;not null"`
	Email           string    `gorm:"unique;not null"`
	Password        string    `gorm:"unique;not null"`
	Name            string    `gorm:"not null"`
	EmailVerifiedAt time.Time `gorm:"column:emailVerifiedAt;type:timestamptz"`
	CreatedAt       time.Time `gorm:"column:createdAt"`
	UpdatedAt       time.Time `gorm:"column:updatedAt"`
}

type Unit struct {
	ID     int `gorm:"primaryKey;not null;autoIncrement"`
	Name   string
	Symbol string
}

type Category struct {
	ID        int       `gorm:"primarykey;not null;autoIncrement"`
	Name      string    `gorm:"not null"`
	CreatedAt time.Time `gorm:"column:createdAt"`
	UpdatedAt time.Time `gorm:"column:updatedAt"`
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
	CostPrice  float64        `gorm:"column:costPrice;type:float8;not null"`
	SellPrice  float64        `gorm:"column:sellPrice;type:float8;not null"`
	CreatedAt  time.Time      `gorm:"column:createdAt"`
	UpdatedAt  time.Time      `gorm:"column:updatedAt"`
	DeletedAt  gorm.DeletedAt `gorm:"column:deletedAt"`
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
	CreatedAt         time.Time `gorm:"column:createdAt"`
	UpdatedAt         time.Time `gorm:"column:updatedAt"`
}

type ProductStock struct {
	ID          int       `gorm:"primaryKey;not null;autoIncrement"`
	ProductID   uuid.UUID `gorm:"column:productId;not null;foreignKey:Product;references:ID;constraint:onDelete:CASCADE"`
	Product     Product
	Type        StockMovementType `gorm:"column:movementType;type:varchar;size:255"`
	Quantity    float64           `gorm:"type:float8;not null"`
	StockBefore float64           `gorm:"column:stockBefore;type:float8;not null"`
	StockAfter  float64           `gorm:"column:stockAfter;type:float8;not null"`
	Notes       string
	CreatedAt   time.Time `gorm:"column:createdAt"`
	UpdatedAt   time.Time `gorm:"column:updatedAt"`
}

type Sale struct {
	ID               uuid.UUID     `gorm:"type:uuid;primaryKey;not null;"`
	InvoiceNumber    string        `gorm:"column:invoiceNumber;not null;unique"`
	SaleDate         time.Time     `gorm:"column:saleDate;type:date;not null;default:CURRENT_DATE"`
	Subtotal         float64       `gorm:"type:float8;not null"`
	Discount         float64       `gorm:"type:float8;min:0;max:100;"`
	Tax              float64       `gorm:"type:float8"`
	Total            float64       `gorm:"type:float8;not null"`
	PaidAmount       float64       `gorm:"column:paidAmount;type:float8;not null"`
	ChangeAmount     float64       `gorm:"column:changeAmount;type:float8;not null"`
	PaymentMethod    PaymentMethod `gorm:"column:paymentMethod"`
	PaymentStatus    PaymentStatus `gorm:"column:paymentStatus"`
	Notes            string
	Items            []SaleItem
	CustomerName     string         `gorm:"column:customerName;type:varchar;size:255"`
	CustomerLocation string         `gorm:"column:customerLocation"`
	DeliveryMethod   DeliveryMethod `gorm:"column:deliveryMethod;type:varchar;size:255"`
	CreatedAt        time.Time      `gorm:"column:createdAt"`
	UpdatedAt        time.Time      `gorm:"column:updatedAt"`
	DeletedAt        gorm.DeletedAt `gorm:"column:deletedAt"`
}

type SaleItem struct {
	ID           int       `gorm:"primaryKey;not null"`
	SaleID       uuid.UUID `gorm:"column:saleId;not null;foreignKey:Sale;references:ID;constraint:onDelete:CASCADE"`
	Sale         Sale
	ProductID    uuid.UUID `gorm:"column:productId;not null;foreignKey:Product;references:ID;constraint:onDelete:SET NULL"`
	Product      Product
	UnitID       int `gorm:"column:unitId;not null;foreignKey:ProductUnit;references:ID;constraint:onDelete:SET NULL"`
	Unit         ProductUnit
	UnitQuantity float64 `gorm:"column:unitQuantity;type:float8;not null"`
	BaseQuantity float64 `gorm:"column:baseQuantity;type:float8;not null"`
	UnitPrice    float64 `gorm:"column:unitPrice;type:float8;not null"`
	Subtotal     float64 `gorm:"type:float8;not null"`
}

type Purchase struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;not null;"`
	PurchaseDate time.Time `gorm:"column:saleDate;type:date;not null;default:CURRENT_DATE"`
	Subtotal     float64   `gorm:"type:float8;not null"`
	Discount     float64   `gorm:"type:float8;min:0;max:100;"`
	Tax          float64   `gorm:"type:float8"`
	Total        float64   `gorm:"type:float8;not null"`
	Notes        string
	Items        []PurchaseItem
	CreatedAt    time.Time      `gorm:"column:createdAt"`
	UpdatedAt    time.Time      `gorm:"column:updatedAt"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deletedAt"`
}

type PurchaseItem struct {
	ID           int       `gorm:"primaryKey;not null"`
	PurchaseID   uuid.UUID `gorm:"column:purchaseId;not null;foreignKey:Purchase;references:ID;constraint:onDelete:CASCADE"`
	Purchase     Purchase
	ProductID    uuid.UUID `gorm:"column:productId;not null;foreignKey:Product;references:ID;constraint:onDelete:SET NULL"`
	Product      Product
	UnitID       int `gorm:"column:unitId;not null;foreignKey:ProductUnit;references:ID;constraint:onDelete:SET NULL"`
	Unit         ProductUnit
	UnitQuantity float64 `gorm:"column:unitQuantity;type:float8;not null"`
	BaseQuantity float64 `gorm:"column:baseQuantity;type:float8;not null"`
	UnitPrice    float64 `gorm:"column:unitPrice;type:float8;not null"`
	Subtotal     float64 `gorm:"type:float8;not null"`
}
