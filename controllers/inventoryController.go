package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// GET: Fetch Inventory & Today's Spend
func GetInventory(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	// 1. Fetch items (🚨 FIX: Strict column name for hotelId and createdAt)
	var items []models.InventoryItem
	config.DB.Preload("Logs", func(db *gorm.DB) *gorm.DB {
		return db.Order("\"createdAt\" desc").Limit(1)
	}).Where("\"hotelId\" = ?", hotelId).Order("name asc").Find(&items)

	// 2. Calculate Today's Spend (🚨 HYPER-OPTIMIZED: Native Postgres SUM)
	today := time.Now().Truncate(24 * time.Hour)
	var todaysSpend float64 = 0

	config.DB.Table("ProcurementLog").
		Where("\"hotelId\" = ? AND \"createdAt\" >= ?", hotelId, today).
		Select("COALESCE(SUM(\"totalCost\"), 0)").
		Scan(&todaysSpend)

	c.JSON(200, gin.H{"items": items, "todaysSpend": todaysSpend})
}

// POST: Add new stock (Transaction)
func AddStock(c *gin.Context) {
	var body struct {
		HotelID   string  `json:"hotelId"`
		Name      string  `json:"name"`
		Category  string  `json:"category"`
		Unit      string  `json:"unit"`
		Quantity  float64 `json:"quantity"`
		TotalCost float64 `json:"totalCost"`
		Supplier  string  `json:"supplier"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Data"})
		return
	}

	unitPrice := body.TotalCost / body.Quantity

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var item models.InventoryItem

		// 🚨 FIX: Strict camelCase "hotelId"
		err := tx.Where("\"hotelId\" = ? AND name = ?", body.HotelID, body.Name).First(&item).Error
		if err == gorm.ErrRecordNotFound {
			item = models.InventoryItem{
				ID:           uuid.New().String(), // Prevent null ID crash
				HotelID:      body.HotelID,
				Name:         body.Name,
				Category:     body.Category,
				Unit:         body.Unit,
				CurrentStock: body.Quantity,
			}
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
		} else {
			// 🚨 FIX: Strict camelCase "currentStock"
			if err := tx.Model(&item).Updates(map[string]interface{}{
				"\"currentStock\"": item.CurrentStock + body.Quantity,
				"category":         body.Category,
				"unit":             body.Unit,
			}).Error; err != nil {
				return err
			}
		}

		supplier := body.Supplier
		if supplier == "" {
			supplier = "Local Market"
		}

		// Save the log directly to the Prisma-created table
		log := map[string]interface{}{
			"id":              uuid.New().String(), // Prevent null ID crash
			"hotelId":         body.HotelID,
			"inventoryItemId": item.ID,
			"quantityAdded":   body.Quantity,
			"totalCost":       body.TotalCost,
			"unitPrice":       unitPrice,
			"supplier":        supplier,
			"createdAt":       time.Now(),
		}
		return tx.Table("ProcurementLog").Create(&log).Error
	})

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to add stock"})
		return
	}
	c.JSON(200, gin.H{"success": true})
}

// PATCH: Edit Item
func EditInventoryItem(c *gin.Context) {
	// 🚨 FIX: Decode directly into the struct so GORM uses the strict gorm:"column:..." tags
	var updateData models.InventoryItem
	if err := c.BindJSON(&updateData); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Data"})
		return
	}

	config.DB.Model(&models.InventoryItem{}).Where("id = ?", updateData.ID).Updates(updateData)
	c.JSON(200, gin.H{"success": true})
}

// DELETE: Remove an item entirely
func DeleteInventoryItem(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.JSON(400, gin.H{"error": "Missing ID"})
		return
	}
	config.DB.Where("id = ?", id).Delete(&models.InventoryItem{})
	c.JSON(200, gin.H{"success": true})
}
