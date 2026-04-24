package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Custom struct to hold the MenuItem + TotalSold calculation
type ItemWithSales struct {
	models.MenuItem
	TotalSold int `json:"totalSold"`
}

// GET: Fetch Marketing Data
func GetMarketingData(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	// 1. Fetch Items and dynamically calculate "Total Sold" using raw SQL for massive speed!
	var itemsWithSales []ItemWithSales
	// 🚨 FIX: Replaced m.hotel_id and oi.menu_item_id with exact Prisma double-quotes
	config.DB.Raw(`
		SELECT m.*, COALESCE(SUM(oi.quantity), 0) as total_sold 
		FROM "MenuItem" m 
		LEFT JOIN "OrderItem" oi ON m.id = oi."menuItemId" 
		WHERE m."hotelId" = ? 
		GROUP BY m.id 
		ORDER BY total_sold DESC
	`, hotelId).Scan(&itemsWithSales)

	// 2. Fetch or Create Loyalty Program
	var loyalty models.LoyaltyProgram
	// 🚨 FIX: Replaced "hotel_id" with "\"hotelId\""
	config.DB.Where("\"hotelId\" = ?", hotelId).FirstOrCreate(&loyalty, models.LoyaltyProgram{HotelID: hotelId})

	// 3. Fetch or Create Marketing Settings
	var settings models.MarketingSettings
	// 🚨 FIX: Replaced "hotel_id" with "\"hotelId\""
	config.DB.Where("\"hotelId\" = ?", hotelId).FirstOrCreate(&settings, models.MarketingSettings{HotelID: hotelId})

	c.JSON(200, gin.H{
		"items":    itemsWithSales,
		"loyalty":  loyalty,
		"settings": settings,
	})
}

// POST: Modular Update System
func UpdateMarketing(c *gin.Context) {
	var body struct {
		Action  string      `json:"action"`
		HotelID string      `json:"hotelId"`
		Payload interface{} `json:"payload"` // Flexible payload
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid JSON payload"})
		return
	}

	if body.Action == "UPDATE_LOYALTY" {
		// 🚨 FIX: Strict column check for updates
		config.DB.Model(&models.LoyaltyProgram{}).Where("\"hotelId\" = ?", body.HotelID).Updates(body.Payload)
	} else if body.Action == "UPDATE_SETTINGS" {
		// 🚨 FIX: Strict column check for updates
		config.DB.Model(&models.MarketingSettings{}).Where("\"hotelId\" = ?", body.HotelID).Updates(body.Payload)
	} else if body.Action == "UPDATE_ITEMS" {
		// Convert payload to a list of maps for updating
		items := body.Payload.([]interface{})
		config.DB.Transaction(func(tx *gorm.DB) error {
			for _, i := range items {
				itemData := i.(map[string]interface{})
				id := itemData["id"].(string)
				delete(itemData, "id") // Don't try to update the ID

				if err := tx.Model(&models.MenuItem{}).Where("id = ?", id).Updates(itemData).Error; err != nil {
					return err
				}
			}
			return nil
		})

		// 🚨 CLEAR CACHE: Because menu items were updated!
		if config.RedisClient != nil {
			config.RedisClient.Del(config.Ctx, "menu:"+body.HotelID)
		}
	}

	c.JSON(200, gin.H{"success": true})
}
