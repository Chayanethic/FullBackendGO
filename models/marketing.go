package models

// 🚨 STRICT MAPPING FOR LOYALTY
type LoyaltyProgram struct {
	ID               string  `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`
	HotelID          string  `json:"hotelId" gorm:"column:hotelId"`
	IsActive         bool    `json:"isActive" gorm:"column:isActive"`
	TargetVisits     int     `json:"targetVisits" gorm:"column:targetVisits"`
	MinSpendPerVisit float64 `json:"minSpendPerVisit" gorm:"column:minSpendPerVisit"`
	RewardType       string  `json:"rewardType" gorm:"column:rewardType"`
	RewardValue      float64 `json:"rewardValue" gorm:"column:rewardValue"`
	CouponCode       string  `json:"couponCode" gorm:"column:couponCode"` // 🚨 FIX: VIP Code
}

func (LoyaltyProgram) TableName() string { return "LoyaltyProgram" }

// 🚨 STRICT MAPPING FOR GLOBAL RULES
type MarketingSettings struct {
	ID      string `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`
	HotelID string `json:"hotelId" gorm:"column:hotelId"`

	BannerActive bool   `json:"bannerActive" gorm:"column:bannerActive"`
	BannerText   string `json:"bannerText" gorm:"column:bannerText"` // 🚨 FIX: Missing Banner Text

	FlashDealActive    bool   `json:"flashDealActive" gorm:"column:flashDealActive"`
	FlashDealType      string `json:"flashDealType" gorm:"column:flashDealType"`       // 🚨 FIX: ENTIRE_MENU or SPECIFIC_ITEMS
	FlashDealItemIds   string `json:"flashDealItemIds" gorm:"column:flashDealItemIds"` // 🚨 FIX: Selected deal items
	FlashDealDiscount  int    `json:"flashDealDiscount" gorm:"column:flashDealDiscount"`
	FlashDealStartTime string `json:"flashDealStartTime" gorm:"column:flashDealStartTime"`
	FlashDealEndTime   string `json:"flashDealEndTime" gorm:"column:flashDealEndTime"`
}

func (MarketingSettings) TableName() string { return "MarketingSettings" }
