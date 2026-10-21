package controllers

import (
	"context"
	"crypto/rand"
	"delivery-backend/config"
	"delivery-backend/models"
	"encoding/hex"
	"encoding/json"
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

	// 1. KIOSK RECENT TRANSACTIONS (Gets ALL items for receipts)
	if c.Query("type") == "recent" {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
		offset := (page - 1) * limit

		var orders []models.Order
		var total int64

		config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND \"orderType\" = 'KIOSK'", hotelId).Count(&total)

		config.DB.Preload("Items.MenuItem").
			Where("\"hotelId\" = ? AND \"orderType\" = 'KIOSK'", hotelId).
			Order("\"createdAt\" desc").
			Limit(limit).
			Offset(offset).
			Find(&orders)

		ist := time.FixedZone("IST", 5*3600+1800)
		now := time.Now().In(ist)
		startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, ist)
		endOfToday := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, ist)

		var todayKioskRev float64
		config.DB.Model(&models.Order{}).
			Where("\"hotelId\" = ? AND \"orderType\" = 'KIOSK' AND \"paymentStatus\" = 'COMPLETED' AND status != 'CANCELLED' AND \"createdAt\" BETWEEN ? AND ?", hotelId, startOfToday, endOfToday).
			Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&todayKioskRev)

		c.JSON(200, gin.H{
			"orders":            orders,
			"hasMore":           int64(page*limit) < total,
			"todayKioskRevenue": todayKioskRev,
		})
		return
	}

	// 2. CUSTOMER PAST ORDERS (Gets ALL items)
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

	// 3. KITCHEN & FLOOR PLAN AUTO-HEALING
	var rawOrders []models.Order
	config.DB.Preload("Items.MenuItem").
		Where("\"hotelId\" = ? AND status != 'COMPLETED' AND status != 'CANCELLED'", hotelId).
		Order("\"createdAt\" desc").
		Find(&rawOrders)

	var kioskSettings models.KioskSetting
	config.DB.Where("\"hotelId\" = ?", hotelId).First(&kioskSettings)

	excludedMap := make(map[string]bool)
	if kioskSettings.IsSmartBypassEnabled && kioskSettings.ExcludedItems != "" && kioskSettings.ExcludedItems != "[]" {
		var excludedList []string
		json.Unmarshal([]byte(kioskSettings.ExcludedItems), &excludedList)
		for _, id := range excludedList {
			excludedMap[id] = true
		}
	}

	var validOrders []models.Order

	for _, o := range rawOrders {
		isCorrupted := false

		if o.OrderType == "DINE_IN" && o.TableNumber == nil {
			isCorrupted = true
		}

		var kitchenItems []models.OrderItem
		if len(o.Items) == 0 {
			isCorrupted = true
		} else {
			for _, item := range o.Items {
				if item.MenuItem.ID == "" {
					isCorrupted = true
					break
				}
				
				// The bypass map ONLY applies if the order came from the KIOSK!
				if o.OrderType == "KIOSK" && excludedMap[item.MenuItemID] {
					continue 
				}
				
				kitchenItems = append(kitchenItems, item)
			}
		}

		if isCorrupted {
			config.DB.Model(&models.Order{}).Where("id = ?", o.ID).Update("status", "CANCELLED")
		} else if len(kitchenItems) > 0 {
			o.Items = kitchenItems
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
		CancelReason  string `json:"cancelReason"` 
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
	if body.CancelReason != "" {
		updates["cancelReason"] = body.CancelReason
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
		SkipKitchen    bool               `json:"skipKitchen"`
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
	
	// 🚨 KIOSK BYPASS LOGIC (Uses Kiosk Settings)
	if finalOrderType == "KIOSK" && body.SkipKitchen {
		initialStatus = "COMPLETED"
	}

	// 🚨 SMART DINE-IN ROUTING LOGIC (Uses Hotel Settings, Unlinked from Kiosk)
	if finalOrderType == "DINE_IN" {
		var hotelInfo models.Hotel
		config.DB.Select("dineInApprovalRule").Where("id = ?", body.HotelID).First(&hotelInfo)
		
		rule := hotelInfo.DineInApprovalRule
		if rule == "" {
			rule = "AUTO_ONLINE_ONLY" 
		}

		if rule == "AUTO_ALL" {
			initialStatus = "PREPARING" 
		} else if rule == "MANUAL_ALL" {
			initialStatus = "UNCONFIRMED" 
		} else {
			if body.PaymentMethod != "CASH" {
				initialStatus = "PREPARING" 
			} else {
				initialStatus = "UNCONFIRMED" 
			}
		}
	}

	// Online orders must not enter the kitchen before server-side payment confirmation.
	if body.PaymentMethod != "CASH" && body.PaymentStatus != "COMPLETED" {
		initialStatus = "UNCONFIRMED"
	}

	for i := range body.Items {
		if body.Items[i].ID == "" {
			body.Items[i].ID = generateStringID()
		}
	}

	ist := time.FixedZone("IST", 5*3600+1800)
	currentISTTime := time.Now().In(ist)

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
		CreatedAt:      currentISTTime,
	}

	if result := config.DB.Create(&newOrder); result.Error != nil {
		c.JSON(500, gin.H{"error": "Failed to create order", "details": result.Error.Error()})
		return
	}

	invalidateRevenueCache(body.HotelID)

	c.JSON(200, newOrder)
}

func EmergencyCleanupKioskOrders(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	var kioskOrderIDs []string
	config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND \"orderType\" = 'KIOSK'", hotelId).Pluck("id", &kioskOrderIDs)

	if len(kioskOrderIDs) > 0 {
		config.DB.Where("\"orderId\" IN ?", kioskOrderIDs).Delete(&models.OrderItem{})
		config.DB.Where("id IN ?", kioskOrderIDs).Delete(&models.Order{})
	}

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
