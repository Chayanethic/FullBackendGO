package models

import "time"

type InventoryItem struct {
	ID       string `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`
	Name     string `json:"name" gorm:"column:name"`
	Category string `json:"category" gorm:"column:category"`
	Unit     string `json:"unit" gorm:"column:unit"`

	// 🚨 EXACT PRISMA COLUMN NAMES
	CurrentStock  float64 `json:"currentStock" gorm:"column:currentStock"`
	LowStockAlert float64 `json:"lowStockAlert" gorm:"column:lowStockAlert;default:10"`
	HotelID       string  `json:"hotelId" gorm:"column:hotelId"`

	// STRICT FOREIGN KEY
	Logs []StockLog `json:"logs" gorm:"foreignKey:InventoryItemID;references:ID"`
}

func (InventoryItem) TableName() string { return "InventoryItem" }

type StockLog struct {
	ID string `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`

	// 🚨 EXACT PRISMA COLUMN NAMES
	InventoryItemID string    `json:"inventoryItemId" gorm:"column:inventoryItemId"`
	QuantityAdded   float64   `json:"quantityAdded" gorm:"column:quantityAdded"`
	UnitPrice       float64   `json:"unitPrice" gorm:"column:unitPrice"`
	TotalCost       float64   `json:"totalCost" gorm:"column:totalCost"`
	Supplier        string    `json:"supplier" gorm:"column:supplier"`
	CreatedAt       time.Time `json:"createdAt" gorm:"column:createdAt;autoCreateTime"`
}

func (StockLog) TableName() string { return "StockLog" }
