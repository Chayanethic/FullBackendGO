package models

// 🚨 STRICT MAPPING FOR MENU CATEGORIES
type Category struct {
	ID      string     `json:"id" gorm:"primaryKey"`
	Name    string     `json:"name" gorm:"column:name"`
	HotelID string     `json:"hotelId" gorm:"column:hotelId"`
	Items   []MenuItem `json:"items" gorm:"foreignKey:CategoryID"`
}

func (Category) TableName() string { return "Category" }

// 🚨 STRICT MAPPING FOR MENU ITEMS (This fixes the ADD button and Math!)
type MenuItem struct {
	ID             string   `json:"id" gorm:"primaryKey"`
	Name           string   `json:"name" gorm:"column:name"`
	Description    string   `json:"description" gorm:"column:description"`
	Price          float64  `json:"price" gorm:"column:price"`
	DeliveryPrice  float64  `json:"deliveryPrice" gorm:"column:deliveryPrice"`
	DiscountPrice  *float64 `json:"discountPrice" gorm:"column:discountPrice"`
	ImageUrl       string   `json:"imageUrl" gorm:"column:imageUrl"`
	IsVeg          bool     `json:"isVeg" gorm:"column:isVeg"`
	IsAvailable    bool     `json:"isAvailable" gorm:"column:isAvailable;default:true"`
	IsHero         bool     `json:"isHero" gorm:"column:isHero"`
	PromotionLabel string   `json:"promotionLabel" gorm:"column:promotionLabel"`
	CategoryID     string   `json:"categoryId" gorm:"column:categoryId"`
	HotelID        string   `json:"hotelId" gorm:"column:hotelId"`
}

func (MenuItem) TableName() string { return "MenuItem" }
