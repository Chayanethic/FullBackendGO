package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Hotel struct {
	ID         string `json:"id" gorm:"primaryKey"`
	Name       string `json:"name" gorm:"column:name"`
	Address    string `json:"address" gorm:"column:address"`
	UpiID      string `json:"upiId" gorm:"column:upiId"`
	OwnerEmail string `json:"ownerEmail" gorm:"column:ownerEmail"`
	GstNumber  string `json:"gstNumber" gorm:"column:gstNumber"`

	CustomTaxes *string `json:"customTaxes" gorm:"column:customTaxes"`

	// 🚨 Only the Security PIN remains here!
	KioskPin string `json:"kioskPin" gorm:"column:kioskPin;default:'1234'"`
}

func (Hotel) TableName() string { return "Hotel" }

func (h *Hotel) BeforeCreate(tx *gorm.DB) (err error) {
	if h.ID == "" {
		h.ID = uuid.New().String()
	}
	return
}
