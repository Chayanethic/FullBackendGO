package models

// 🚨 STRICT MAPPING FOR LOYALTY
type LoyaltyProgram struct {
	ID               string `json:"id" gorm:"primaryKey"`
	HotelID          string `json:"hotelId" gorm:"column:hotelId"` // Fixes the crash!
	IsActive         bool   `json:"isActive" gorm:"column:isActive"`
	TargetVisits     int    `json:"targetVisits" gorm:"column:targetVisits"`
	MinSpendPerVisit int    `json:"minSpendPerVisit" gorm:"column:minSpendPerVisit"`
	RewardType       string `json:"rewardType" gorm:"column:rewardType"`
	RewardValue      int    `json:"rewardValue" gorm:"column:rewardValue"`
}

func (LoyaltyProgram) TableName() string { return "LoyaltyProgram" }

type MarketingSettings struct {
	ID string `json:"id" gorm:"primaryKey;default:gen_random_uuid()"` // Or however you have it

	// 🚨 THE FIX: Force GORM to use camelCase here!
	HotelID string `json:"hotelId" gorm:"column:hotelId"`

	FlashDealActive    bool   `json:"flashDealActive" gorm:"column:flashDealActive"`
	FlashDealDiscount  int    `json:"flashDealDiscount" gorm:"column:flashDealDiscount"`
	FlashDealStartTime string `json:"flashDealStartTime" gorm:"column:flashDealStartTime"`
	FlashDealEndTime   string `json:"flashDealEndTime" gorm:"column:flashDealEndTime"`
}

// Ensure the table name maps correctly too!
func (MarketingSettings) TableName() string { return "MarketingSettings" }
