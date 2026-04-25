package superadmin

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetGlobalDashboard(c *gin.Context) {
	// 🚨 MANUAL OVERRIDE: If the frontend requests a hard refresh, run the 3 AM job NOW!
	forceRefresh := c.Query("forceRefresh") == "true"
	if forceRefresh {
		RunDailySnapshot()
	}

	var lastSnapshot PlatformSnapshot
	result := config.DB.Order("date desc").First(&lastSnapshot)

	if result.Error != nil {
		RunDailySnapshot()
		config.DB.Order("date desc").First(&lastSnapshot)
	}

	c.JSON(200, gin.H{
		"success": true,
		"data":    lastSnapshot,
	})
}

// Add this below GetRestaurants

func GetRestaurantInsights(c *gin.Context) {
	hotelId := c.Param("id")
	insightType := c.Query("type") // "financials", "top_items", or "inventory"

	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing Hotel ID"})
		return
	}

	// 🚨 OPTIMIZATION: Only run the specific queries the Super Admin asked for!

	switch insightType {
	case "financials":
		var dailyRev, monthlyRev float64
		var totalOrders int64
		var avgOrder float64

		today := time.Now().Format("2006-01-02") + " 00:00:00"
		thisMonth := time.Now().Format("2006-01") + "-01 00:00:00"

		config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND status != 'CANCELLED' AND \"createdAt\" >= ?", hotelId, today).Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&dailyRev)
		config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND status != 'CANCELLED' AND \"createdAt\" >= ?", hotelId, thisMonth).Select("COALESCE(SUM(\"totalAmount\"), 0), COUNT(id)").Row().Scan(&monthlyRev, &totalOrders)

		if totalOrders > 0 {
			avgOrder = monthlyRev / float64(totalOrders)
		}

		c.JSON(200, gin.H{"success": true, "data": gin.H{
			"dailyEarnings":     dailyRev,
			"monthlyEarnings":   monthlyRev,
			"averageOrderValue": avgOrder,
			"monthlyOrders":     totalOrders,
		}})
		return

	// Inside GetRestaurantInsights:

	case "top_items":
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		limit := 5
		offset := (page - 1) * limit

		type TopItem struct {
			Name      string `json:"name"`
			TotalSold int    `json:"totalSold"`
		}
		topItems := []TopItem{}

		// Count total unique items sold so we know if there is a "Next Page"
		var totalItems int64
		config.DB.Raw(`
			SELECT COUNT(DISTINCT m.id)
			FROM "OrderItem" oi JOIN "MenuItem" m ON oi."menuItemId" = m.id JOIN "Order" o ON oi."orderId" = o.id
			WHERE o."hotelId" = ? AND o.status != 'CANCELLED'
		`, hotelId).Scan(&totalItems)

		// Fetch ONLY the 5 items for the current page
		config.DB.Raw(`
			SELECT m.name, COALESCE(SUM(oi.quantity), 0) as total_sold
			FROM "OrderItem" oi JOIN "MenuItem" m ON oi."menuItemId" = m.id JOIN "Order" o ON oi."orderId" = o.id
			WHERE o."hotelId" = ? AND o.status != 'CANCELLED'
			GROUP BY m.id, m.name ORDER BY total_sold DESC LIMIT ? OFFSET ?
		`, hotelId, limit, offset).Scan(&topItems)

		// We return an object now, so the frontend knows if it should show the button
		c.JSON(200, gin.H{"success": true, "data": gin.H{
			"items":   topItems,
			"hasMore": int64(page*limit) < totalItems,
		}})
		return

	// Inside GetRestaurantInsights:

	case "inventory":
		// 1. Total Revenue (All Time)
		var allTimeRev float64
		config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND status != 'CANCELLED'", hotelId).Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&allTimeRev)

		// 2. Total Import Spend (How much they spent buying stock)
		var totalImportSpend float64
		config.DB.Table("\"StockLog\"").
			Joins("JOIN \"InventoryItem\" on \"InventoryItem\".id = \"StockLog\".\"inventoryItemId\"").
			Where("\"InventoryItem\".\"hotelId\" = ?", hotelId).
			Select("COALESCE(SUM(\"StockLog\".\"totalCost\"), 0)").Scan(&totalImportSpend)

		// 3. Raw Material Used (Exact Usage Cost)
		var inventoryCost float64
		config.DB.Table("\"UsageLog\"").
			Where("\"hotelId\" = ?", hotelId).
			Select("COALESCE(SUM(\"costUsed\"), 0)").Scan(&inventoryCost)

		// 4. Wastage & Loss (Exact Spoilage Cost)
		var wastageLoss float64
		config.DB.Table("\"WastageLog\"").
			Where("\"hotelId\" = ?", hotelId).
			Select("COALESCE(SUM(\"costLost\"), 0)").Scan(&wastageLoss)

		// 5. TRUE PROFIT Calculation
		trueProfit := allTimeRev - inventoryCost - wastageLoss

		// Smart Health Status Logic
		healthStatus := "EXCELLENT"
		if allTimeRev > 0 {
			if wastageLoss > (allTimeRev * 0.10) { // If wastage is > 10% of revenue
				healthStatus = "HIGH WASTAGE"
			} else if inventoryCost > (allTimeRev * 0.40) { // If food cost is > 40% of revenue
				healthStatus = "HIGH FOOD COST"
			}
		} else if allTimeRev == 0 && (inventoryCost > 0 || wastageLoss > 0) {
			healthStatus = "LOSSING MONEY"
		}

		c.JSON(200, gin.H{"success": true, "data": gin.H{
			"allTimeRevenue":   allTimeRev,
			"totalImportSpend": totalImportSpend,
			"inventoryCost":    inventoryCost,
			"wastageLoss":      wastageLoss,
			"trueProfit":       trueProfit,
			"healthStatus":     healthStatus,
		}})
		return

	default:
		c.JSON(400, gin.H{"error": "Invalid insight type requested"})
	}
}

func GetCustomersHQ(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 10 // Pagination to protect DB
	offset := (page - 1) * limit

	var customers []models.Customer
	var total int64

	config.DB.Model(&models.Customer{}).Count(&total)
	// Fetch lightweight customer list
	config.DB.Order("\"createdAt\" desc").Limit(limit).Offset(offset).Find(&customers)

	c.JSON(200, gin.H{
		"success":   true,
		"customers": customers,
		"hasMore":   int64(page*limit) < total,
	})
}

func GetCustomerInsightsHQ(c *gin.Context) {
	customerId := c.Param("id")
	insightType := c.Query("type")

	if customerId == "" {
		c.JSON(400, gin.H{"error": "Missing Customer ID"})
		return
	}

	switch insightType {
	case "overview":
		var totalSpent float64
		var totalVisits int64
		config.DB.Model(&models.Order{}).Where("\"customerId\" = ? AND status != 'CANCELLED'", customerId).Select("COALESCE(SUM(\"totalAmount\"), 0), COUNT(id)").Row().Scan(&totalSpent, &totalVisits)

		var avgOrder float64
		if totalVisits > 0 {
			avgOrder = totalSpent / float64(totalVisits)
		}

		c.JSON(200, gin.H{"success": true, "data": gin.H{
			"totalSpent":        totalSpent,
			"totalVisits":       totalVisits,
			"averageOrderValue": avgOrder,
		}})
		return

	// Inside GetCustomerInsightsHQ:

	case "top_hotels":
		type TopHotel struct {
			HotelName string `json:"hotelName"`
			Visits    int    `json:"visits"`
		}
		// 🚨 FIX: Initialize as an empty array so it NEVER sends 'null' to React
		topHotels := []TopHotel{}

		config.DB.Raw(`
			SELECT h.name as hotel_name, COUNT(o.id) as visits
			FROM "Order" o JOIN "Hotel" h ON o."hotelId" = h.id
			WHERE o."customerId" = ? AND o.status != 'CANCELLED'
			GROUP BY h.id, h.name ORDER BY visits DESC LIMIT 5
		`, customerId).Scan(&topHotels)
		c.JSON(200, gin.H{"success": true, "data": topHotels})
		return

	case "favorites":
		type FavItem struct {
			Name  string `json:"name"`
			Count int    `json:"count"`
		}
		// 🚨 FIX: Initialize as an empty array
		favs := []FavItem{}

		config.DB.Raw(`
			SELECT m.name, COALESCE(SUM(oi.quantity), 0) as count
			FROM "OrderItem" oi JOIN "MenuItem" m ON oi."menuItemId" = m.id JOIN "Order" o ON oi."orderId" = o.id
			WHERE o."customerId" = ? AND o.status != 'CANCELLED'
			GROUP BY m.id, m.name ORDER BY count DESC LIMIT 5
		`, customerId).Scan(&favs)
		c.JSON(200, gin.H{"success": true, "data": favs})
		return
	}
}

// ==========================================
// 🖼️ GLOBAL ASSET IMAGE LIBRARY
// ==========================================
func GetAssets(c *gin.Context) {
	config.DB.AutoMigrate(&AssetImage{}) // Ensure table exists
	var assets []AssetImage
	var total int64

	search := c.Query("search")
	category := c.Query("category")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 15 // 🚨 Only fetch 15 images at a time!
	offset := (page - 1) * limit

	query := config.DB.Model(&AssetImage{})

	if search != "" {
		query = query.Where("name ILIKE ? OR category ILIKE ?", "%"+search+"%", "%"+search+"%")
	}
	if category != "" && category != "ALL" {
		query = query.Where("category = ?", category)
	}

	// Count total for "Load More" logic
	query.Count(&total)

	// Fetch only the specific chunk of images
	query.Order("created_at desc").Limit(limit).Offset(offset).Find(&assets)

	c.JSON(200, gin.H{
		"success": true,
		"assets":  assets,
		"hasMore": int64(page*limit) < total, // Tells React if there are more images
	})
}

func CreateAsset(c *gin.Context) {
	config.DB.AutoMigrate(&AssetImage{})
	var body AssetImage
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Data"})
		return
	}

	// Generate a unique ID for the asset
	body.ID = "ast" + strings.ReplaceAll(uuid.New().String(), "-", "")[:12]
	body.CreatedAt = time.Now()

	if err := config.DB.Create(&body).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to save asset"})
		return
	}
	c.JSON(200, gin.H{"success": true, "asset": body})
}

func DeleteAsset(c *gin.Context) {
	id := c.Param("id")
	config.DB.Where("id = ?", id).Delete(&AssetImage{})
	c.JSON(200, gin.H{"success": true})
}
