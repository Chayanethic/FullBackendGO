package models

import "time"

type Order struct {
	ID string `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`

	HotelID   string    `json:"hotelId" gorm:"column:hotelId;index:idx_hotel_status;index:idx_hotel_status_date"`
	Status    string    `json:"status" gorm:"column:status;default:'PREPARING';index:idx_hotel_status;index:idx_hotel_status_date"`
	CreatedAt time.Time `json:"createdAt" gorm:"column:createdAt;autoCreateTime;index:idx_created_desc,sort:desc;index:idx_hotel_status_date"`

	TableNumber   *int    `json:"tableNumber" gorm:"column:tableNumber"`
	CustomerID    *string `json:"customerId" gorm:"column:customerId"`
	TotalAmount   float64 `json:"totalAmount" gorm:"column:totalAmount"`
	PaymentMethod string  `json:"paymentMethod" gorm:"column:paymentMethod"`
	PaymentStatus string  `json:"paymentStatus" gorm:"column:paymentStatus;default:'PENDING'"`

	IsSplitPayment bool    `json:"isSplitPayment" gorm:"column:isSplitPayment;default:false"`
	CashAmount     float64 `json:"cashAmount" gorm:"column:cashAmount;default:0"`
	OnlineAmount   float64 `json:"onlineAmount" gorm:"column:onlineAmount;default:0"`

	OrderType     string `json:"orderType" gorm:"column:orderType;default:'DINE_IN'"`
	VipRewardUsed bool   `json:"vipRewardUsed" gorm:"column:vipRewardUsed;default:false"`

	// 🚨 NEW: Stores the rejection reason from the Floor Plan Manager
	CancelReason  string `json:"cancelReason" gorm:"column:cancelReason"`

	// 🚨 FIX: Added OnDelete CASCADE so corrupted orders vanish cleanly!
	Items []OrderItem `json:"items" gorm:"foreignKey:OrderID;references:ID;constraint:OnDelete:CASCADE;"`
}

func (Order) TableName() string { return "Order" }

type OrderItem struct {
	ID         string   `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`
	OrderID    string   `json:"orderId" gorm:"column:orderId"`
	MenuItemID string   `json:"menuItemId" gorm:"column:menuItemId"`
	Quantity   int      `json:"quantity" gorm:"column:quantity"`
	MenuItem   MenuItem `json:"menuItem" gorm:"foreignKey:MenuItemID;references:ID"`
}

func (OrderItem) TableName() string { return "OrderItem" }