package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"encoding/json" // 🚨 ADDED: We need this to translate the taxes!

	"github.com/gin-gonic/gin"
)

// GET: Fetch Hotel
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

	// 🚨 TRANSLATOR: Convert the CustomTaxes string back into an Array for Next.js!
	var parsedTaxes []map[string]interface{}
	if hotel.CustomTaxes != nil && *hotel.CustomTaxes != "" {
		json.Unmarshal([]byte(*hotel.CustomTaxes), &parsedTaxes)
	} else {
		parsedTaxes = make([]map[string]interface{}, 0) // Give Next.js a safe empty array
	}

	// Send exactly what Next.js is expecting
	c.JSON(200, gin.H{
		"id":          hotel.ID,
		"name":        hotel.Name,
		"address":     hotel.Address,
		"upiId":       hotel.UpiID,
		"gstNumber":   hotel.GstNumber,
		"ownerEmail":  hotel.OwnerEmail,
		"customTaxes": parsedTaxes, // Now this is a real Array! No more React crashes!
	})
}

// PATCH: Update Hotel Settings (Taxes, UPI, etc.)
func UpdateHotel(c *gin.Context) {
	var body struct {
		HotelID     string                   `json:"hotelId"`
		Name        string                   `json:"name"`
		Address     string                   `json:"address"`
		UpiID       string                   `json:"upiId"`
		GstNumber   string                   `json:"gstNumber"`
		CustomTaxes []map[string]interface{} `json:"customTaxes"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid JSON payload"})
		return
	}

	if body.CustomTaxes == nil {
		body.CustomTaxes = make([]map[string]interface{}, 0)
	}

	// 🚨 TRANSLATOR: Convert the Next.js Array back into a JSON String for PostgreSQL!
	taxesBytes, _ := json.Marshal(body.CustomTaxes)
	taxesString := string(taxesBytes)

	// 🚨 FIX: Replaced snake_case with strict camelCase!
	config.DB.Model(&models.Hotel{}).Where("id = ?", body.HotelID).Updates(map[string]interface{}{
		"name":        body.Name,
		"address":     body.Address,
		"upiId":       body.UpiID,
		"gstNumber":   body.GstNumber,
		"customTaxes": taxesString, // Safely save as a JSON string
	})

	c.JSON(200, gin.H{"success": true})
}
