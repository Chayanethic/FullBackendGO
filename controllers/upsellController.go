package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"github.com/gin-gonic/gin"
)

// ==========================================
// 🧑‍💻 ADMIN UPSELL ROUTES
// ==========================================

func GetUpsells(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	var campaigns []models.UpsellCampaign
	if err := config.DB.Where("\"hotelId\" = ?", hotelId).Order("\"createdAt\" desc").Find(&campaigns).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch campaigns"})
		return
	}
	c.JSON(200, campaigns)
}

func CreateUpsell(c *gin.Context) {
	var input models.UpsellCampaign
	if err := c.BindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": "Invalid payload"})
		return
	}

	// 🚨 Re-using your exact 25-character safe ID function!
	input.ID = generateSafeID()

	if err := config.DB.Create(&input).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to save upsell campaign"})
		return
	}
	c.JSON(201, input)
}

func UpdateUpsellStatus(c *gin.Context) {
	id := c.Param("id")
	var body struct {
		IsActive bool `json:"isActive"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Data"})
		return
	}

	if err := config.DB.Model(&models.UpsellCampaign{}).Where("id = ?", id).Update("\"isActive\"", body.IsActive).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to update status"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

func DeleteUpsell(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Where("id = ?", id).Delete(&models.UpsellCampaign{}).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to delete"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

// ==========================================
// 🍔 CUSTOMER ROUTE (Blazing Fast Reads)
// ==========================================

func GetActiveUpsellsForCustomer(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	var activeCampaigns []models.UpsellCampaign
	// Uses the exact composite index we made
	if err := config.DB.Where("\"hotelId\" = ? AND \"isActive\" = ?", hotelId, true).Find(&activeCampaigns).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch active campaigns"})
		return
	}
	c.JSON(200, activeCampaigns)
}