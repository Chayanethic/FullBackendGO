package models

import "time"

type Order struct {
	ID string `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`

	HotelID   string    `json:"hotelId" gorm:"column:hotelId;index:idx_hotel_status;index:idx_hotel_status_date"`
	Status    string    `json:"status" gorm:"column:status;default:'PREPARING';index:idx_hotel_status;index:idx_hotel_status_date"`
	CreatedAt time.Time `json:"createdAt" gorm:"column:createdAt;autoCreateTime;index:idx_created_desc,sort:desc;index:idx_hotel_status_date"`

	TableNumber   *int    `json:"tableNumber" gorm:"column:tableNumber"` // 🚨 Database strictly wants an INT
	CustomerID    *string `json:"customerId" gorm:"column:customerId"`
	TotalAmount   float64 `json:"totalAmount" gorm:"column:totalAmount"`
	PaymentMethod string  `json:"paymentMethod" gorm:"column:paymentMethod"`

	// 🚨 FIX: Added PaymentStatus so the database knows where to save it!
	PaymentStatus string `json:"paymentStatus" gorm:"column:paymentStatus;default:'PENDING'"`

	OrderType     string      `json:"orderType" gorm:"column:orderType;default:'DINE_IN'"`
	VipRewardUsed bool        `json:"vipRewardUsed" gorm:"column:vipRewardUsed;default:false"`
	Items         []OrderItem `json:"items" gorm:"foreignKey:OrderID;references:ID"`
}

func (Order) TableName() string { return "Order" }

type OrderItem struct {
	ID string `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`

	OrderID    string `json:"orderId" gorm:"column:orderId"`
	MenuItemID string `json:"menuItemId" gorm:"column:menuItemId"`
	Quantity   int    `json:"quantity" gorm:"column:quantity"`

	MenuItem MenuItem `json:"menuItem" gorm:"foreignKey:MenuItemID;references:ID"`
}

func (OrderItem) TableName() string { return "OrderItem" }
