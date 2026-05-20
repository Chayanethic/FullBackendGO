package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"encoding/json"

	"github.com/gin-gonic/gin"
)

func GetHotel(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	var hotel models.Hotel
	result := config.DB.Where("id = ?", hotelId).First(&hotel)

	if result.Error != nil {
		c.JSON(404, gin.H{"error": "Hotel not found"})
		return
	}

	var parsedTaxes []map[string]interface{}
	if hotel.CustomTaxes != nil && *hotel.CustomTaxes != "" {
		json.Unmarshal([]byte(*hotel.CustomTaxes), &parsedTaxes)
	} else {
		parsedTaxes = make([]map[string]interface{}, 0)
	}

	c.JSON(200, gin.H{
		"id":                 hotel.ID,
		"name":               hotel.Name,
		"address":            hotel.Address,
		"upiId":              hotel.UpiID,
		"gstNumber":          hotel.GstNumber,
		"ownerEmail":         hotel.OwnerEmail,
		"customTaxes":        parsedTaxes,
		// 🚨 FIX: Ensure the new fields are sent to the frontend!
		"kioskPin":           hotel.KioskPin,
		"dineInApprovalRule": hotel.DineInApprovalRule,
	})
}

func UpdateHotel(c *gin.Context) {
	config.DB.AutoMigrate(&models.Hotel{})

	// 🚨 OPTIMIZATION: Because this is a map, if the frontend only sends {"kioskPin": "9999"}, 
	// GORM will ONLY update the kioskPin column in the database! Highly efficient.
	var body map[string]interface{}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Data format"})
		return
	}

	hotelId, ok := body["hotelId"].(string)
	if !ok || hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	delete(body, "hotelId")

	if customTaxes, exists := body["customTaxes"]; exists {
		taxBytes, _ := json.Marshal(customTaxes)
		body["customTaxes"] = string(taxBytes)
	}

	if err := config.DB.Table("Hotel").Where("id = ?", hotelId).Updates(body).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to update hotel settings", "details": err.Error()})
		return
	}

	c.JSON(200, gin.H{"success": true})
}

func VerifyKioskPin(c *gin.Context) {
	config.DB.AutoMigrate(&models.Hotel{})

	var body struct {
		HotelID string `json:"hotelId"`
		Pin     string `json:"pin"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid data format"})
		return
	}

	var hotel struct {
		KioskPin string `gorm:"column:kioskPin"`
	}

	if err := config.DB.Table("Hotel").Select("kioskPin").Where("id = ?", body.HotelID).First(&hotel).Error; err != nil {
		c.JSON(404, gin.H{"error": "Hotel not found"})
		return
	}

	if hotel.KioskPin == body.Pin {
		c.JSON(200, gin.H{"success": true, "message": "Kiosk Unlocked"})
	} else {
		c.JSON(401, gin.H{"success": false, "error": "Incorrect PIN"})
	}
}