package models

import "time"

type OtpCode struct {
	ID        string    `json:"id" gorm:"primaryKey"`
	Phone     string    `json:"phone" gorm:"column:phone"`
	Code      string    `json:"code" gorm:"column:code"`
	ExpiresAt time.Time `json:"expiresAt" gorm:"column:expiresAt"` // Strict camelCase!
}

func (OtpCode) TableName() string { return "OtpCode" }

type Customer struct {
	ID    string `json:"id" gorm:"primaryKey"`
	Phone string `json:"phone" gorm:"column:phone"`
	Name  string `json:"name" gorm:"column:name"`
}

func (Customer) TableName() string { return "Customer" }
