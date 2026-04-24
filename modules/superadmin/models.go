package superadmin

import "time"

type PlatformSnapshot struct {
	ID                  uint      `gorm:"primaryKey" json:"id"`
	Date                time.Time `gorm:"uniqueIndex" json:"date"`
	TotalHotels         int64     `json:"totalHotels"`
	TotalOrders         int64     `json:"totalOrders"`
	TotalCustomers      int64     `json:"totalCustomers"` // 🚨 NEW METRIC
	GrossPlatformVolume float64   `json:"grossPlatformVolume"`
	OurCommission       float64   `json:"ourCommission"`
	CreatedAt           time.Time `json:"createdAt"`
}
