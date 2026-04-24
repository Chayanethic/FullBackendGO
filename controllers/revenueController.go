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
	ProjectedRev  float64   `json:"projectedRev"`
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

	if startDate == "" {
		startDate = time.Now().AddDate(0, 0, -7).Format("2006-01-02")
	}
	if endDate == "" {
		endDate = time.Now().Format("2006-01-02")
	}

	// 🚨 REDIS CACHE CHECK (This cache is perfectly safe because OrderController clears it instantly)
	cacheKey := fmt.Sprintf("revenue:%s:%s:%s:p%d:ana%v", hotelId, startDate, endDate, page, isAnalyze)

	if config.RedisClient != nil && !isDownload && !forceRefresh {
		cachedData, err := config.RedisClient.Get(config.Ctx, cacheKey).Result()
		if err == nil {
			fmt.Println("⚡ Served Revenue from Redis (0 DB Cost)")
			c.Header("Content-Type", "application/json")
			c.String(200, cachedData)
			return
		}
	}

	fmt.Println("🐢 Calculating Revenue via PostgreSQL")

	startDateTime := startDate + " 00:00:00"
	endDateTime := endDate + " 23:59:59"

	var todayRev, periodRev float64
	var periodOrders int64

	todayStart := time.Now().Format("2006-01-02") + " 00:00:00"

	config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND status != 'CANCELLED' AND \"createdAt\" >= ?", hotelId, todayStart).Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&todayRev)
	config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND status != 'CANCELLED' AND \"createdAt\" BETWEEN ? AND ?", hotelId, startDateTime, endDateTime).Select("COALESCE(SUM(\"totalAmount\"), 0), COUNT(id)").Row().Scan(&periodRev, &periodOrders)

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
		`, hotelId, startDateTime, endDateTime).Scan(&topItems)

		advancedData = &AdvancedAnalytics{
			TopItems:      topItems,
			InventoryCost: periodRev * 0.32,
			WastageLoss:   periodRev * 0.05,
			ProjectedRev:  (periodRev / 7.0) * 7,
		}
	}

	var topCustomers []TopCustomer
	if page == 1 {
		config.DB.Raw(`
			SELECT COALESCE(c.name, 'Unknown') as name, COALESCE(c.phone, 'N/A') as phone, COALESCE(SUM(o."totalAmount"), 0) as total_spent, COUNT(o.id) as total_visits 
			FROM "Order" o JOIN "Customer" c ON o."customerId" = c.id 
			WHERE o."hotelId" = ? AND o.status != 'CANCELLED' AND o."createdAt" BETWEEN ? AND ?
			GROUP BY c.id, c.name, c.phone ORDER BY total_spent DESC LIMIT 3
		`, hotelId, startDateTime, endDateTime).Scan(&topCustomers)
	}

	var chartData []ChartData
	if page == 1 {
		config.DB.Raw(`
			SELECT TO_CHAR(DATE("createdAt"), 'Mon DD') as date, COALESCE(SUM("totalAmount"), 0) as amount
			FROM "Order" WHERE "hotelId" = ? AND status != 'CANCELLED' AND "createdAt" BETWEEN ? AND ?
			GROUP BY DATE("createdAt") ORDER BY DATE("createdAt") ASC
		`, hotelId, startDateTime, endDateTime).Scan(&chartData)
	}

	var transactions []models.Order
	var totalTx int64
	baseQuery := config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND status != 'CANCELLED' AND \"createdAt\" BETWEEN ? AND ?", hotelId, startDateTime, endDateTime)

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
		},
		"topCustomers":  topCustomers,
		"chartData":     chartData,
		"transactions":  transactions,
		"hasMore":       int64(page*limit) < totalTx,
		"advancedStats": advancedData,
	}

	// 🚨 LONG CACHE (Safe because it gets invalidated by orderController)
	if config.RedisClient != nil && !isDownload {
		jsonBytes, _ := json.Marshal(responseData)
		config.RedisClient.Set(config.Ctx, cacheKey, jsonBytes, 24*time.Hour)
	}

	c.JSON(200, responseData)
}
