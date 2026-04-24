package models

type DiningTable struct {
	ID            string `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`
	Number        int    `json:"number" gorm:"column:number"`
	Capacity      int    `json:"capacity" gorm:"column:capacity"`
	OccupiedSeats int    `json:"occupiedSeats" gorm:"column:occupiedSeats"`
	HotelID       string `json:"hotelId" gorm:"column:hotelId"`
}

// Ensure this matches the exact table name Prisma created in your database
func (DiningTable) TableName() string { return "DiningTable" }
