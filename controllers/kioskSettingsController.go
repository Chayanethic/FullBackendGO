package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"

	"github.com/gin-gonic/gin"
)

func GetKioskSettings(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	config.DB.AutoMigrate(&models.KioskSetting{})

	var settings models.KioskSetting
	if err := config.DB.First(&settings, "\"hotelId\" = ?", hotelId).Error; err != nil {
		c.JSON(200, gin.H{
			"hotelId":              hotelId,
			"gstPercentage":        5,
			"customTaxes":          "[]",
			"excludedItems":        "[]",
			"isSmartBypassEnabled": false,
		})
		return
	}

	c.JSON(200, settings)
}

func UpdateKioskSettings(c *gin.Context) {
	config.DB.AutoMigrate(&models.KioskSetting{})

	// 🚨 OPTIMIZATION: Uses a map so we only update the exact fields you click "Save" on!
	var body map[string]interface{}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid data"})
		return
	}

	hotelId, ok := body["hotelId"].(string)
	if !ok || hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	// Ensure record exists before partial update
	var existing models.KioskSetting
	config.DB.FirstOrCreate(&existing, models.KioskSetting{HotelID: hotelId})

	if err := config.DB.Model(&models.KioskSetting{}).Where("\"hotelId\" = ?", hotelId).Updates(body).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to update settings"})
		return
	}

	c.JSON(200, gin.H{"success": true})
}
