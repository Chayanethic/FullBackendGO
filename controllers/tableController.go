package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	// 🚨 ADD THIS IMPORT
)

// The structure for our "Smart Merge" Floor Plan
type SmartTable struct {
	models.DiningTable
	CurrentOrder *models.Order `json:"currentOrder"`
	Status       string        `json:"status"`
}

// GET: Fetch the Floor Plan
func GetFloorPlan(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	// 1. 🚨 FIX: Used exact Prisma column name "\"hotelId\""
	var tables []models.DiningTable
	config.DB.Where("\"hotelId\" = ?", hotelId).Order("number asc").Find(&tables)

	// 2. 🚨 FIX: Updated Order query to use "\"hotelId\""
	var activeOrders []models.Order
	config.DB.Preload("Items.MenuItem").
		Where("\"hotelId\" = ? AND status != ?", hotelId, "COMPLETED").
		Find(&activeOrders)

	// 3. Smart Merge
	var smartFloorPlan []SmartTable

	for _, table := range tables {
		var currentOrder *models.Order

		// Find if this table has an active order
		for i, order := range activeOrders {
			if order.TableNumber != nil && *order.TableNumber == table.Number {
				currentOrder = &activeOrders[i]
				break
			}
		}

		// Determine status
		status := "AVAILABLE"
		if currentOrder != nil {
			status = currentOrder.Status
		}

		smartFloorPlan = append(smartFloorPlan, SmartTable{
			DiningTable:  table,
			CurrentOrder: currentOrder,
			Status:       status,
		})
	}

	c.JSON(200, smartFloorPlan)
}

// PATCH: Edit Seats
func EditSeats(c *gin.Context) {
	var body struct {
		TableID       string `json:"tableId"`
		Capacity      int    `json:"capacity"`
		OccupiedSeats int    `json:"occupiedSeats"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Data"})
		return
	}

	// 🚨 FIX: Use the exact camelCase column names in the update map
	if err := config.DB.Model(&models.DiningTable{}).Where("id = ?", body.TableID).
		Updates(map[string]interface{}{
			"capacity":          body.Capacity,
			"\"occupiedSeats\"": body.OccupiedSeats,
		}).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to update seats"})
		return
	}

	c.JSON(200, gin.H{"success": true})
}

// POST: Create a new Dining Table
func CreateTable(c *gin.Context) {
	var newTable models.DiningTable
	if err := c.BindJSON(&newTable); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Table Data"})
		return
	}

	// 🚨 FIX: Generate a unique ID in Go before saving to Postgres!
	newTable.ID = uuid.New().String()

	if err := config.DB.Create(&newTable).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create table"})
		return
	}

	c.JSON(200, newTable)
}

// DELETE: Remove a Table
func DeleteTable(c *gin.Context) {
	id := c.Param("id") // URL Parameter

	if err := config.DB.Where("id = ?", id).Delete(&models.DiningTable{}).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to delete table"})
		return
	}

	c.JSON(200, gin.H{"success": true})
}
