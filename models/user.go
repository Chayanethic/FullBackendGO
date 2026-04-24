package models

type User struct {
	ID      string  `json:"id" gorm:"primaryKey;default:gen_random_uuid()"`
	Email   string  `json:"email" gorm:"unique"`
	Role    string  `json:"role" gorm:"default:'HOTEL_ADMIN'"`
	HotelID *string `json:"hotelId"` // Pointer so it can be null initially
}

func (User) TableName() string { return "User" } // Matches Prisma
