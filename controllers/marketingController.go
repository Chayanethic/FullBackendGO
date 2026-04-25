package controllers

import (
	"context"
	"delivery-backend/config"
	"delivery-backend/models"
	"encoding/json"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ItemWithSales struct {
	models.MenuItem
	TotalSold int `json:"totalSold" gorm:"column:total_sold"`
}

func GetMarketingData(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	cacheKey := "marketing:" + hotelId
	if config.RedisClient != nil {
		cached, err := config.RedisClient.Get(context.Background(), cacheKey).Result()
		if err == nil {
			c.Header("Content-Type", "application/json")
			c.String(200, cached)
			return
		}
	}

	var itemsWithSales []ItemWithSales
	config.DB.Raw(`
		SELECT m.*, COALESCE(SUM(oi.quantity), 0) as total_sold 
		FROM "MenuItem" m 
		LEFT JOIN "OrderItem" oi ON m.id = oi."menuItemId" 
		WHERE m."hotelId" = ? 
		GROUP BY m.id 
		ORDER BY total_sold DESC
	`, hotelId).Scan(&itemsWithSales)

	var loyalty models.LoyaltyProgram
	config.DB.Where("\"hotelId\" = ?", hotelId).FirstOrCreate(&loyalty, models.LoyaltyProgram{HotelID: hotelId})

	var settings models.MarketingSettings
	config.DB.Where("\"hotelId\" = ?", hotelId).FirstOrCreate(&settings, models.MarketingSettings{HotelID: hotelId})

	response := gin.H{
		"items":    itemsWithSales,
		"loyalty":  loyalty,
		"settings": settings,
	}

	if config.RedisClient != nil {
		jsonBytes, _ := json.Marshal(response)
		config.RedisClient.Set(context.Background(), cacheKey, jsonBytes, 1*time.Hour)
	}

	c.JSON(200, response)
}

// 🚨 FAST, LIGHTWEIGHT API (Now handles specific Flash Deal Items!)
func GetActiveCampaigns(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	cacheKey := "campaigns:" + hotelId
	if config.RedisClient != nil {
		cached, err := config.RedisClient.Get(context.Background(), cacheKey).Result()
		if err == nil {
			c.Header("Content-Type", "application/json")
			c.String(200, cached)
			return
		}
	}

	var settings models.MarketingSettings
	config.DB.Select("flashDealType", "flashDealItemIds", "flashDealActive").Where("\"hotelId\" = ?", hotelId).First(&settings)

	var campaigns []models.MenuItem
	query := config.DB.Where("\"hotelId\" = ? AND \"isAvailable\" = true", hotelId)

	if settings.FlashDealActive && settings.FlashDealType == "SPECIFIC_ITEMS" && settings.FlashDealItemIds != "" {
		ids := strings.Split(settings.FlashDealItemIds, ",")
		query = query.Where("(\"promotionLabel\" IS NOT NULL AND \"promotionLabel\" != '') OR \"isHero\" = true OR id IN ?", ids)
	} else {
		query = query.Where("\"promotionLabel\" IS NOT NULL AND \"promotionLabel\" != '' OR \"isHero\" = true")
	}

	query.Find(&campaigns)
	response := gin.H{"success": true, "campaigns": campaigns}

	if config.RedisClient != nil {
		jsonBytes, _ := json.Marshal(response)
		config.RedisClient.Set(context.Background(), cacheKey, jsonBytes, 1*time.Hour)
	}

	c.JSON(200, response)
}

func UpdateMarketing(c *gin.Context) {
	var body struct {
		Action  string      `json:"action"`
		HotelID string      `json:"hotelId"`
		Payload interface{} `json:"payload"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid JSON payload"})
		return
	}

	config.DB.AutoMigrate(&models.LoyaltyProgram{}, &models.MarketingSettings{}, &models.MenuItem{})

	if body.Action == "UPDATE_LOYALTY" {
		config.DB.Model(&models.LoyaltyProgram{}).Where("\"hotelId\" = ?", body.HotelID).Updates(body.Payload)
	} else if body.Action == "UPDATE_SETTINGS" {
		config.DB.Model(&models.MarketingSettings{}).Where("\"hotelId\" = ?", body.HotelID).Updates(body.Payload)
	} else if body.Action == "UPDATE_ITEMS" {
		items := body.Payload.([]interface{})
		config.DB.Transaction(func(tx *gorm.DB) error {
			for _, i := range items {
				itemData := i.(map[string]interface{})
				id := itemData["id"].(string)

				delete(itemData, "id")
				delete(itemData, "totalSold")
				delete(itemData, "total_sold")

				if dp, exists := itemData["discountPrice"]; exists && dp == "" {
					itemData["discountPrice"] = nil
				}

				if err := tx.Model(&models.MenuItem{}).Where("id = ?", id).Updates(itemData).Error; err != nil {
					return err
				}
			}
			return nil
		})

		if config.RedisClient != nil {
			config.RedisClient.Del(context.Background(), "menu:"+body.HotelID)
		}
	}

	if config.RedisClient != nil {
		config.RedisClient.Del(context.Background(), "marketing:"+body.HotelID)
		config.RedisClient.Del(context.Background(), "campaigns:"+body.HotelID)
	}

	c.JSON(200, gin.H{"success": true})
}
