package models

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// 🚨 STRICT PRISMA MAPPING
// 🚨 STRICT PRISMA MAPPING
type Hotel struct {
	ID         string `json:"id" gorm:"primaryKey"`
	Name       string `json:"name" gorm:"column:name"`
	Address    string `json:"address" gorm:"column:address"`
	UpiID      string `json:"upiId" gorm:"column:upiId"`
	OwnerEmail string `json:"ownerEmail" gorm:"column:ownerEmail"`
	GstNumber  string `json:"gstNumber" gorm:"column:gstNumber"`

	// 🚨 THE FIX: Added a * to make it a pointer.
	// This forces Go to send NULL instead of a blank string ('')!
	CustomTaxes *string `json:"customTaxes" gorm:"column:customTaxes"`
}

func (Hotel) TableName() string { return "Hotel" }

// Ensure ID is generated
func (h *Hotel) BeforeCreate(tx *gorm.DB) (err error) {
	if h.ID == "" {
		h.ID = uuid.New().String()
	}
	return
}
