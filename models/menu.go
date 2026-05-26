package models

// 🚨 STRICT MAPPING FOR MENU CATEGORIES
type Category struct {
	ID       string `json:"id" gorm:"primaryKey"`
	Name     string `json:"name" gorm:"column:name"`
	ImageUrl string `json:"imageUrl" gorm:"column:imageUrl"` // 🚨 NEW: Category image URL for HorizontalCategory display
	HotelID  string `json:"hotelId" gorm:"column:hotelId"`
	// 🚨 FIX: Added OnDelete:CASCADE to automatically delete all items when category is deleted!
	Items []MenuItem `json:"items" gorm:"foreignKey:CategoryID;constraint:OnDelete:CASCADE;"`
}

func (Category) TableName() string { return "Category" }

// 🚨 STRICT MAPPING FOR MENU ITEMS
type MenuItem struct {
	ID            string   `json:"id" gorm:"primaryKey"`
	Name          string   `json:"name" gorm:"column:name"`
	Description   string   `json:"description" gorm:"column:description"`
	Price         float64  `json:"price" gorm:"column:price"`
	DeliveryPrice float64  `json:"deliveryPrice" gorm:"column:deliveryPrice"`
	DiscountPrice *float64 `json:"discountPrice" gorm:"column:discountPrice"`
	ImageUrl      string   `json:"imageUrl" gorm:"column:imageUrl"`
	IsVeg         bool     `json:"isVeg" gorm:"column:isVeg"`
	IsAvailable   bool     `json:"isAvailable" gorm:"column:isAvailable;default:true"`
	IsHero        bool     `json:"isHero" gorm:"column:isHero"`

	// 🚨 NEW FEATURE: If true, this item will be hidden from the Kitchen Display (e.g., Coke, Water)
	SkipKitchen bool `json:"skipKitchen" gorm:"column:skipKitchen;default:false"`

	PromotionLabel string  `json:"promotionLabel" gorm:"column:promotionLabel"`
	PromotionText  string  `json:"promotionText" gorm:"column:promotionText"`   // 🚨 FIX: Combo Details
	ComboItemIds   string  `json:"comboItemIds" gorm:"column:comboItemIds"`     // 🚨 FIX: Selected Combo IDs
	ComboBasePrice float64 `json:"comboBasePrice" gorm:"column:comboBasePrice"` // 🚨 FIX: Combo Total Real Price

	CategoryID string `json:"categoryId" gorm:"column:categoryId"`
	HotelID    string `json:"hotelId" gorm:"column:hotelId"`
}

func (MenuItem) TableName() string { return "MenuItem" }