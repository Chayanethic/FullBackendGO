package models

import "time"

// 🚨 STRICT MAPPING FOR ADVANCED MARKETING ENGINE
type UpsellCampaign struct {
	ID                  string    `json:"id" gorm:"primaryKey;column:id"`
	HotelID             string    `json:"hotelId" gorm:"column:hotelId"`
	Type                string    `json:"type" gorm:"column:type"` 
	Title               string    `json:"title" gorm:"column:title"`
	ImageURL            string    `json:"imageUrl" gorm:"column:imageUrl"`
	CollectionPosition  string    `json:"collectionPosition" gorm:"column:collectionPosition"`
	TriggerItemID       *string   `json:"triggerItemId" gorm:"column:triggerItemId"`
	OfferItemIDs        string    `json:"offerItemIds" gorm:"column:offerItemIds;type:jsonb"` 
	ItemTags            string    `json:"itemTags" gorm:"column:itemTags;type:jsonb"`
	CartThreshold       float64   `json:"cartThreshold" gorm:"column:cartThreshold"`
	CartDiscountPercent float64   `json:"cartDiscountPercent" gorm:"column:cartDiscountPercent"` 
	DiscountedPrice     float64   `json:"discountedPrice" gorm:"column:discountedPrice"`
	BundleItems         string    `json:"bundleItems" gorm:"column:bundleItems;type:jsonb"` 
	
	// 🚨 NEW FEATURES: Nested Categories & Welcome Popup
	Subcategories       string    `json:"subcategories" gorm:"column:subcategories;type:jsonb"`
	PopupDelay          int       `json:"popupDelay" gorm:"column:popupDelay"`

	IsActive            bool      `json:"isActive" gorm:"column:isActive;default:true"`
	CreatedAt           time.Time `json:"createdAt" gorm:"column:createdAt;autoCreateTime"`
	UpdatedAt           time.Time `json:"updatedAt" gorm:"column:updatedAt;autoUpdateTime"`
}

func (UpsellCampaign) TableName() string { return "UpsellCampaign" }