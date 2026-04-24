package models

import "time"

type InventoryItem struct {
	ID            string     `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`
	Name          string     `json:"name" gorm:"column:name"`
	Category      string     `json:"category" gorm:"column:category"`
	Unit          string     `json:"unit" gorm:"column:unit"`
	CurrentStock  float64    `json:"currentStock" gorm:"column:currentStock"`
	LowStockAlert float64    `json:"lowStockAlert" gorm:"column:lowStockAlert;default:10"`
	LastUnitPrice float64    `json:"lastUnitPrice" gorm:"column:lastUnitPrice;default:0"`
	HotelID       string     `json:"hotelId" gorm:"column:hotelId"`
	Logs          []StockLog `json:"logs" gorm:"foreignKey:InventoryItemID;references:ID"`
}

func (InventoryItem) TableName() string { return "InventoryItem" }

type StockLog struct {
	ID              string    `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`
	InventoryItemID string    `json:"inventoryItemId" gorm:"column:inventoryItemId"`
	QuantityAdded   float64   `json:"quantityAdded" gorm:"column:quantityAdded"`
	UnitPrice       float64   `json:"unitPrice" gorm:"column:unitPrice"`
	TotalCost       float64   `json:"totalCost" gorm:"column:totalCost"`
	Supplier        string    `json:"supplier" gorm:"column:supplier"`
	CreatedAt       time.Time `json:"createdAt" gorm:"column:createdAt;autoCreateTime"`
}

func (StockLog) TableName() string { return "StockLog" }

type WastageLog struct {
	ID              string    `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`
	InventoryItemID string    `json:"inventoryItemId" gorm:"column:inventoryItemId"`
	ItemName        string    `json:"itemName" gorm:"column:itemName"`
	Quantity        float64   `json:"quantity" gorm:"column:quantity"`
	CostLost        float64   `json:"costLost" gorm:"column:costLost"`
	Reason          string    `json:"reason" gorm:"column:reason"`
	HotelID         string    `json:"hotelId" gorm:"column:hotelId"`
	CreatedAt       time.Time `json:"createdAt" gorm:"column:createdAt;autoCreateTime"`
}

func (WastageLog) TableName() string { return "WastageLog" }

// 🚨 NEW: Daily Usage Tracker
type UsageLog struct {
	ID              string    `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`
	InventoryItemID string    `json:"inventoryItemId" gorm:"column:inventoryItemId"`
	ItemName        string    `json:"itemName" gorm:"column:itemName"`
	QuantityUsed    float64   `json:"quantityUsed" gorm:"column:quantityUsed"`
	CostUsed        float64   `json:"costUsed" gorm:"column:costUsed"`
	HotelID         string    `json:"hotelId" gorm:"column:hotelId"`
	CreatedAt       time.Time `json:"createdAt" gorm:"column:createdAt;autoCreateTime"`
}

func (UsageLog) TableName() string { return "UsageLog" }
