package models

type KioskSetting struct {
	HotelID              string  `json:"hotelId" gorm:"primaryKey;column:hotelId"`
	GstPercentage        float64 `json:"gstPercentage" gorm:"column:gstPercentage;default:5"`
	CustomTaxes          string  `json:"customTaxes" gorm:"column:customTaxes;type:text;default:'[]'"`
	IsSmartBypassEnabled bool    `json:"isSmartBypassEnabled" gorm:"column:isSmartBypassEnabled;default:false"` // 🚨 NEW
	ExcludedItems        string  `json:"excludedItems" gorm:"column:excludedItems;type:text;default:'[]'"`
}

func (KioskSetting) TableName() string { return "KioskSetting" }
