package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type TopCustomer struct {
	Name        string  `json:"name"`
	Phone       string  `json:"phone"`
	TotalSpent  float64 `json:"totalSpent"`
	TotalVisits int     `json:"totalVisits"`
}

type ChartData struct {
	Date   string  `json:"date"`
	Amount float64 `json:"amount"`
}

type TopItem struct {
	Name      string  `json:"name"`
	TotalSold int     `json:"totalSold"`
	Revenue   float64 `json:"revenue"`
}

type AdvancedAnalytics struct {
	TopItems      []TopItem `json:"topItems"`
	InventoryCost float64   `json:"inventoryCost"`
	WastageLoss   float64   `json:"wastageLoss"`
	Profit        float64   `json:"profit"` // 🚨 True Profit
}

func GetRevenueDashboard(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 8
	offset := (page - 1) * limit
	isDownload := c.Query("download") == "true"
	isAnalyze := c.Query("analyze") == "true"
	forceRefresh := c.Query("forceRefresh") == "true"

	startDate := c.Query("startDate")
	endDate := c.Query("endDate")

	// 🚨 THE FIX: Bulletproof Timezone Math (IST)
	ist := time.FixedZone("IST", 5*3600+1800) // +05:30

	if startDate == "" {
		startDate = time.Now().In(ist).AddDate(0, 0, -7).Format("2006-01-02")
	}
	if endDate == "" {
		endDate = time.Now().In(ist).Format("2006-01-02")
	}

	cacheKey := fmt.Sprintf("revenue:%s:%s:%s:p%d:ana%v", hotelId, startDate, endDate, page, isAnalyze)

	if config.RedisClient != nil && !isDownload && !forceRefresh {
		cachedData, err := config.RedisClient.Get(config.Ctx, cacheKey).Result()
		if err == nil {
			c.Header("Content-Type", "application/json")
			c.String(200, cachedData)
			return
		}
	}

	// Parse the frontend dates into strict IST, then convert to UTC for the database
	parsedStart, _ := time.ParseInLocation("2006-01-02", startDate, ist)
	parsedEnd, _ := time.ParseInLocation("2006-01-02", endDate, ist)

	startUTC := parsedStart.UTC()
	endUTC := time.Date(parsedEnd.Year(), parsedEnd.Month(), parsedEnd.Day(), 23, 59, 59, 999999999, ist).UTC()

	var todayRev, periodRev float64
	var periodOrders int64

	// Calculate "Today" securely in IST
	now := time.Now().In(ist)
	todayStartUTC := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, ist).UTC()

	// Base Order Metrics
	config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND status != 'CANCELLED' AND \"createdAt\" >= ?", hotelId, todayStartUTC).Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&todayRev)
	config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND status != 'CANCELLED' AND \"createdAt\" BETWEEN ? AND ?", hotelId, startUTC, endUTC).Select("COALESCE(SUM(\"totalAmount\"), 0), COUNT(id)").Row().Scan(&periodRev, &periodOrders)

	// 🚨 THE MULTI-CHANNEL REVENUE BREAKDOWN
	var kioskRev, dineInRev, deliveryRev float64
	config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND \"orderType\" = 'KIOSK' AND status != 'CANCELLED' AND \"createdAt\" BETWEEN ? AND ?", hotelId, startUTC, endUTC).Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&kioskRev)
	config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND \"orderType\" = 'DINE_IN' AND status != 'CANCELLED' AND \"createdAt\" BETWEEN ? AND ?", hotelId, startUTC, endUTC).Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&dineInRev)
	config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND \"orderType\" = 'DELIVERY' AND status != 'CANCELLED' AND \"createdAt\" BETWEEN ? AND ?", hotelId, startUTC, endUTC).Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&deliveryRev)

	var avgOrder float64
	if periodOrders > 0 {
		avgOrder = periodRev / float64(periodOrders)
	}

	var advancedData *AdvancedAnalytics
	if isAnalyze {
		var topItems []TopItem
		config.DB.Raw(`
			SELECT m.name, COALESCE(SUM(oi.quantity), 0) as total_sold, COALESCE(SUM(oi.quantity * m.price), 0) as revenue
			FROM "OrderItem" oi JOIN "MenuItem" m ON oi."menuItemId" = m.id JOIN "Order" o ON oi."orderId" = o.id
			WHERE o."hotelId" = ? AND o.status != 'CANCELLED' AND o."createdAt" BETWEEN ? AND ?
			GROUP BY m.id, m.name ORDER BY total_sold DESC LIMIT 5
		`, hotelId, startUTC, endUTC).Scan(&topItems)

		// 🚨 REAL RAW MATERIAL COST
		var inventoryCost float64
		config.DB.Table("\"UsageLog\"").
			Where("\"hotelId\" = ? AND \"createdAt\" BETWEEN ? AND ?", hotelId, startUTC, endUTC).
			Select("COALESCE(SUM(\"costUsed\"), 0)").Scan(&inventoryCost)

		// 🚨 REAL WASTAGE COST
		var wastageLoss float64
		config.DB.Table("\"WastageLog\"").
			Where("\"hotelId\" = ? AND \"createdAt\" BETWEEN ? AND ?", hotelId, startUTC, endUTC).
			Select("COALESCE(SUM(\"costLost\"), 0)").Scan(&wastageLoss)

		// 🚨 TRUE PROFIT CALCULATION
		profit := periodRev - inventoryCost - wastageLoss

		advancedData = &AdvancedAnalytics{
			TopItems:      topItems,
			InventoryCost: inventoryCost,
			WastageLoss:   wastageLoss,
			Profit:        profit,
		}
	}

	var topCustomers []TopCustomer
	if page == 1 {
		config.DB.Raw(`
			SELECT COALESCE(c.name, 'Unknown') as name, COALESCE(c.phone, 'N/A') as phone, COALESCE(SUM(o."totalAmount"), 0) as total_spent, COUNT(o.id) as total_visits 
			FROM "Order" o JOIN "Customer" c ON o."customerId" = c.id 
			WHERE o."hotelId" = ? AND o.status != 'CANCELLED' AND o."createdAt" BETWEEN ? AND ?
			GROUP BY c.id, c.name, c.phone ORDER BY total_spent DESC LIMIT 3
		`, hotelId, startUTC, endUTC).Scan(&topCustomers)
	}

	var chartData []ChartData
	if page == 1 {
		config.DB.Raw(`
			SELECT TO_CHAR(DATE("createdAt" AT TIME ZONE 'Asia/Kolkata'), 'Mon DD') as date, COALESCE(SUM("totalAmount"), 0) as amount
			FROM "Order" WHERE "hotelId" = ? AND status != 'CANCELLED' AND "createdAt" BETWEEN ? AND ?
			GROUP BY DATE("createdAt" AT TIME ZONE 'Asia/Kolkata') ORDER BY DATE("createdAt" AT TIME ZONE 'Asia/Kolkata') ASC
		`, hotelId, startUTC, endUTC).Scan(&chartData)
	}

	var transactions []models.Order
	var totalTx int64
	baseQuery := config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND status != 'CANCELLED' AND \"createdAt\" BETWEEN ? AND ?", hotelId, startUTC, endUTC)

	if isDownload {
		baseQuery.Order("\"createdAt\" desc").Find(&transactions)
	} else {
		baseQuery.Count(&totalTx)
		baseQuery.Order("\"createdAt\" desc").Limit(limit).Offset(offset).Find(&transactions)
	}

	responseData := gin.H{
		"stats": gin.H{
			"todayRevenue":      todayRev,
			"periodRevenue":     periodRev,
			"averageOrderValue": avgOrder,
			"totalOrders":       periodOrders,
			"kioskRevenue":      kioskRev,    // 🚨 Pushed to frontend!
			"dineInRevenue":     dineInRev,   // 🚨 Pushed to frontend!
			"deliveryRevenue":   deliveryRev, // 🚨 Pushed to frontend!
		},
		"topCustomers":  topCustomers,
		"chartData":     chartData,
		"transactions":  transactions,
		"hasMore":       int64(page*limit) < totalTx,
		"advancedStats": advancedData,
	}

	if config.RedisClient != nil && !isDownload && !forceRefresh {
		jsonBytes, _ := json.Marshal(responseData)
		config.RedisClient.Set(config.Ctx, cacheKey, jsonBytes, 24*time.Hour)
	}

	c.JSON(200, responseData)
}
