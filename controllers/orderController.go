package controllers

import (
	"context"
	"crypto/rand"
	"delivery-backend/config"
	"delivery-backend/models"
	"encoding/hex"
	"strconv"

	"github.com/gin-gonic/gin"
)

// 🚨 UNIQUE ID GENERATOR: Go must manually generate CUID-like strings for Postgres!
func generateStringID() string {
	bytes := make([]byte, 12)
	rand.Read(bytes)
	return "c" + hex.EncodeToString(bytes)
}

// 🚨 PRODUCTION HELPER: Instantly wipes the revenue cache when money moves!
func invalidateRevenueCache(hotelId string) {
	if config.RedisClient != nil {
		ctx := context.Background()
		keys, err := config.RedisClient.Keys(ctx, "revenue:"+hotelId+":*").Result()
		if err == nil {
			for _, key := range keys {
				config.RedisClient.Del(ctx, key)
			}
		}
	}
}

func GetOrders(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	customerId := c.Query("customerId")
	if customerId != "" {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "5"))
		offset := (page - 1) * limit

		var orders []models.Order
		var totalOrders int64

		config.DB.Model(&models.Order{}).Where("\"customerId\" = ? AND \"hotelId\" = ?", customerId, hotelId).Count(&totalOrders)

		config.DB.Where("\"customerId\" = ? AND \"hotelId\" = ?", customerId, hotelId).
			Preload("Items").
			Preload("Items.MenuItem").
			Order("\"createdAt\" desc").
			Limit(limit).
			Offset(offset).
			Find(&orders)

		// 🚨 SECURE STATS CALCULATOR (Separates All-Time vs Streak) 🚨
		var allOrders []models.Order
		config.DB.Where("\"customerId\" = ? AND \"hotelId\" = ?", customerId, hotelId).Order("\"createdAt\" asc").Find(&allOrders)

		var loyalty models.LoyaltyProgram
		config.DB.Where("\"hotelId\" = ?", hotelId).First(&loyalty)

		var allTimeVisits int64 = 0
		var allTimeSpent float64 = 0
		var streakVisits int64 = 0
		var streakSpent float64 = 0
		minSpend := loyalty.MinSpendPerVisit

		for _, o := range allOrders {
			// 1. Always track All-Time Profile Stats
			allTimeVisits++
			allTimeSpent += o.TotalAmount

			// 2. Track Streak Stats (Resets when reward used)
			if o.VipRewardUsed {
				streakVisits = 0
				streakSpent = 0
			} else if o.TotalAmount >= minSpend {
				streakVisits++
				streakSpent += o.TotalAmount
			}
		}

		c.JSON(200, gin.H{
			"orders":       orders,
			"hasMore":      int64(page*limit) < totalOrders,
			"totalVisits":  allTimeVisits, // Goes to Profile
			"totalSpent":   allTimeSpent,  // Goes to Profile
			"streakVisits": streakVisits,  // Goes to VIP Goal
			"streakSpent":  streakSpent,   // Goes to VIP Goal
		})
		return
	}

	var orders []models.Order
	config.DB.Preload("Items.MenuItem").
		Where("\"hotelId\" = ? AND status != ?", hotelId, "COMPLETED").
		Order("\"createdAt\" desc").
		Find(&orders)

	c.JSON(200, orders)
}

func UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")

	var body struct {
		Status string `json:"status"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid JSON"})
		return
	}

	if err := config.DB.Model(&models.Order{}).Where("id = ?", id).Update("status", body.Status).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to update order"})
		return
	}

	var order models.Order
	config.DB.Select("\"hotelId\"").Where("id = ?", id).First(&order)
	if order.HotelID != "" {
		invalidateRevenueCache(order.HotelID)
	}

	c.JSON(200, gin.H{"success": true, "id": id, "status": body.Status})
}

func CreateOrder(c *gin.Context) {
	// 🚨 BULLETPROOF DATABASE FIX: This line instantly forces PostgreSQL to add the missing "paymentStatus" column!
	config.DB.AutoMigrate(&models.Order{})

	var body struct {
		HotelID       string             `json:"hotelId"`
		TableNumber   interface{}        `json:"tableNumber"`
		CustomerID    *string            `json:"customerId"`
		PaymentMethod string             `json:"paymentMethod"`
		PaymentStatus string             `json:"paymentStatus"`
		TotalAmount   float64            `json:"totalAmount"`
		VipRewardUsed bool               `json:"vipRewardUsed"`
		Items         []models.OrderItem `json:"items"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid checkout data", "details": err.Error()})
		return
	}

	var parsedTableNumber *int
	if body.TableNumber != nil {
		switch v := body.TableNumber.(type) {
		case float64:
			val := int(v)
			parsedTableNumber = &val
		case string:
			if val, err := strconv.Atoi(v); err == nil {
				parsedTableNumber = &val
			}
		}
	}

	orderType := "DELIVERY"
	if parsedTableNumber != nil {
		orderType = "DINE_IN"
	}

	for i := range body.Items {
		if body.Items[i].ID == "" {
			body.Items[i].ID = generateStringID()
		}
	}

	newOrder := models.Order{
		ID:            generateStringID(),
		HotelID:       body.HotelID,
		TableNumber:   parsedTableNumber,
		CustomerID:    body.CustomerID,
		TotalAmount:   body.TotalAmount,
		Status:        "PREPARING",
		OrderType:     orderType,
		PaymentMethod: body.PaymentMethod,
		PaymentStatus: body.PaymentStatus, // This is now safe to use!
		VipRewardUsed: body.VipRewardUsed,
		Items:         body.Items,
	}

	if result := config.DB.Create(&newOrder); result.Error != nil {
		c.JSON(500, gin.H{"error": "Failed to create order", "details": result.Error.Error()})
		return
	}

	invalidateRevenueCache(body.HotelID)

	c.JSON(200, newOrder)
}
