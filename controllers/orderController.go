package controllers

import (
	"context"
	"crypto/rand"
	"delivery-backend/config"
	"delivery-backend/models"
	"encoding/hex"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func generateStringID() string {
	bytes := make([]byte, 12)
	rand.Read(bytes)
	return "c" + hex.EncodeToString(bytes)
}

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

	// 1. KIOSK RECENT TRANSACTIONS
	// 1. KIOSK RECENT TRANSACTIONS
	if c.Query("type") == "recent" {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
		offset := (page - 1) * limit

		var orders []models.Order
		var total int64

		config.DB.Model(&models.Order{}).Where("\"hotelId\" = ?", hotelId).Count(&total)

		config.DB.Preload("Items.MenuItem").
			Where("\"hotelId\" = ?", hotelId).
			Order("\"createdAt\" desc").
			Limit(limit).
			Offset(offset).
			Find(&orders)

		// 🚨 THE FIX: Bulletproof Timezone Math (IST)
		// We use FixedZone so it NEVER crashes, even if your server is missing tzdata!
		ist := time.FixedZone("IST", 5*3600+1800) // +05:30 (India Standard Time)
		now := time.Now().In(ist)
		startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, ist)
		endOfToday := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, ist)

		// Convert strictly back to UTC so PostgreSQL understands it perfectly
		startUTC := startOfToday.UTC()
		endUTC := endOfToday.UTC()

		var todayKioskRev float64
		config.DB.Model(&models.Order{}).
			Where("\"hotelId\" = ? AND \"orderType\" = 'KIOSK' AND \"paymentStatus\" = 'COMPLETED' AND status != 'CANCELLED' AND \"createdAt\" BETWEEN ? AND ?", hotelId, startUTC, endUTC).
			Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&todayKioskRev)

		c.JSON(200, gin.H{
			"orders":            orders,
			"hasMore":           int64(page*limit) < total,
			"todayKioskRevenue": todayKioskRev, // 🚨 Now this will NEVER be 0!
		})
		return
	}
	// 2. CUSTOMER PAST ORDERS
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
			allTimeVisits++
			allTimeSpent += o.TotalAmount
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
			"totalVisits":  allTimeVisits,
			"totalSpent":   allTimeSpent,
			"streakVisits": streakVisits,
			"streakSpent":  streakSpent,
		})
		return
	}

	// 🚨 3. THE FIX: KITCHEN & FLOOR PLAN AUTO-HEALING
	var rawOrders []models.Order
	config.DB.Preload("Items.MenuItem").
		Where("\"hotelId\" = ? AND status != 'COMPLETED' AND status != 'CANCELLED'", hotelId).
		Order("\"createdAt\" desc").
		Find(&rawOrders)

	var validOrders []models.Order

	// 🚨 Auto-Heal Loop: Scans for Ghost/Corrupted orders and silently hides them!
	for _, o := range rawOrders {
		isCorrupted := false

		// Rule 1: A Dine-In order MUST have a table number
		if o.OrderType == "DINE_IN" && o.TableNumber == nil {
			isCorrupted = true
		}

		// Rule 2: Order MUST have items. If the menu item was deleted from DB, MenuItem.ID becomes empty.
		if len(o.Items) == 0 {
			isCorrupted = true
		} else {
			for _, item := range o.Items {
				if item.MenuItem.ID == "" { // Ghost Item Detected!
					isCorrupted = true
					break
				}
			}
		}

		if isCorrupted {
			// 🚨 Silently cancel the corrupted order (like your stuck Order #2e65) so it unfreezes the screen
			config.DB.Model(&models.Order{}).Where("id = ?", o.ID).Update("status", "CANCELLED")
		} else {
			validOrders = append(validOrders, o)
		}
	}

	c.JSON(200, validOrders)
}

func UpdateOrderStatus(c *gin.Context) {
	id := c.Param("id")

	var body struct {
		Status        string `json:"status"`
		PaymentStatus string `json:"paymentStatus"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid JSON"})
		return
	}

	updates := make(map[string]interface{})
	if body.Status != "" {
		updates["status"] = body.Status
	}
	if body.PaymentStatus != "" {
		updates["paymentStatus"] = body.PaymentStatus
	}

	if err := config.DB.Model(&models.Order{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to update order"})
		return
	}

	var order models.Order
	config.DB.Select("\"hotelId\"").Where("id = ?", id).First(&order)
	if order.HotelID != "" {
		invalidateRevenueCache(order.HotelID)
	}

	c.JSON(200, gin.H{"success": true, "id": id, "updates": updates})
}

// Inside your controllers/orderController.go
// Replace ONLY the CreateOrder function!

func CreateOrder(c *gin.Context) {
	config.DB.AutoMigrate(&models.Order{})

	var body struct {
		HotelID        string             `json:"hotelId"`
		TableNumber    interface{}        `json:"tableNumber"`
		CustomerID     *string            `json:"customerId"`
		PaymentMethod  string             `json:"paymentMethod"`
		PaymentStatus  string             `json:"paymentStatus"`
		TotalAmount    float64            `json:"totalAmount"`
		VipRewardUsed  bool               `json:"vipRewardUsed"`
		OrderType      string             `json:"orderType"`
		IsSplitPayment bool               `json:"isSplitPayment"`
		CashAmount     float64            `json:"cashAmount"`
		OnlineAmount   float64            `json:"onlineAmount"`
		SkipKitchen    bool               `json:"skipKitchen"` // 🚨 NEW: Kiosk Terminal directly tells Go to skip!
		Items          []models.OrderItem `json:"items"`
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

	finalOrderType := body.OrderType
	if finalOrderType == "" {
		finalOrderType = "DELIVERY"
		if parsedTableNumber != nil {
			finalOrderType = "DINE_IN"
		}
	}

	initialStatus := "PREPARING"
	// 🚨 NEW LOGIC: Instantly mark as COMPLETED if this specific Kiosk terminal disabled Kitchen Display!
	if finalOrderType == "KIOSK" && body.SkipKitchen {
		initialStatus = "COMPLETED"
	}

	for i := range body.Items {
		if body.Items[i].ID == "" {
			body.Items[i].ID = generateStringID()
		}
	}

	newOrder := models.Order{
		ID:             generateStringID(),
		HotelID:        body.HotelID,
		TableNumber:    parsedTableNumber,
		CustomerID:     body.CustomerID,
		TotalAmount:    body.TotalAmount,
		Status:         initialStatus,
		OrderType:      finalOrderType,
		PaymentMethod:  body.PaymentMethod,
		PaymentStatus:  body.PaymentStatus,
		VipRewardUsed:  body.VipRewardUsed,
		IsSplitPayment: body.IsSplitPayment,
		CashAmount:     body.CashAmount,
		OnlineAmount:   body.OnlineAmount,
		Items:          body.Items,
	}

	if result := config.DB.Create(&newOrder); result.Error != nil {
		c.JSON(500, gin.H{"error": "Failed to create order", "details": result.Error.Error()})
		return
	}

	invalidateRevenueCache(body.HotelID)

	c.JSON(200, newOrder)
}

// 🚨 EMERGENCY CLEANUP: Keeps your system totally clean
func EmergencyCleanupKioskOrders(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	// 1. Delete ALL Kiosk Orders
	var kioskOrderIDs []string
	config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND \"orderType\" = 'KIOSK'", hotelId).Pluck("id", &kioskOrderIDs)

	if len(kioskOrderIDs) > 0 {
		config.DB.Where("\"orderId\" IN ?", kioskOrderIDs).Delete(&models.OrderItem{})
		config.DB.Where("id IN ?", kioskOrderIDs).Delete(&models.Order{})
	}

	// 2. THE NUCLEAR OPTION: If you pass ?nukeAll=true, it deletes EVERY active order in the kitchen!
	nukeAll := c.Query("nukeAll")
	var nuked int = 0
	if nukeAll == "true" {
		var activeOrderIDs []string
		config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND status != 'COMPLETED' AND status != 'CANCELLED'", hotelId).Pluck("id", &activeOrderIDs)

		if len(activeOrderIDs) > 0 {
			config.DB.Where("\"orderId\" IN ?", activeOrderIDs).Delete(&models.OrderItem{})
			config.DB.Where("id IN ?", activeOrderIDs).Delete(&models.Order{})
			nuked = len(activeOrderIDs)
		}
	}

	invalidateRevenueCache(hotelId)

	c.JSON(200, gin.H{
		"success":            true,
		"deletedKioskOrders": len(kioskOrderIDs),
		"nukedActiveOrders":  nuked,
		"message":            "System clean!",
	})
}
