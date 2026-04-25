package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func generateInventoryID() string {
	id := strings.ReplaceAll(uuid.New().String(), "-", "")
	return "inv" + id[:22]
}
func generateLogID() string {
	id := strings.ReplaceAll(uuid.New().String(), "-", "")
	return "log" + id[:22]
}

var migrateOnce sync.Once

func ensureMigrated() {
	migrateOnce.Do(func() {
		config.DB.AutoMigrate(&models.InventoryItem{}, &models.StockLog{}, &models.WastageLog{}, &models.UsageLog{})
	})
}

// =====================================
// 1. INVENTORY SUMMARY & VALUATION
// =====================================
func GetInventorySummary(c *gin.Context) {
	ensureMigrated()
	hotelId := c.Query("hotelId")

	today := time.Now().Truncate(24 * time.Hour)
	var todayCost float64
	config.DB.Table("\"StockLog\"").
		Joins("JOIN \"InventoryItem\" on \"InventoryItem\".id = \"StockLog\".\"inventoryItemId\"").
		Where("\"InventoryItem\".\"hotelId\" = ? AND \"StockLog\".\"createdAt\" >= ?", hotelId, today).
		Select("COALESCE(SUM(\"StockLog\".\"totalCost\"), 0)").Scan(&todayCost)

	now := time.Now()
	firstOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	var monthlySpend float64
	config.DB.Table("\"StockLog\"").
		Joins("JOIN \"InventoryItem\" on \"InventoryItem\".id = \"StockLog\".\"inventoryItemId\"").
		Where("\"InventoryItem\".\"hotelId\" = ? AND \"StockLog\".\"createdAt\" >= ?", hotelId, firstOfMonth).
		Select("COALESCE(SUM(\"StockLog\".\"totalCost\"), 0)").Scan(&monthlySpend)

	var monthlyLoss float64
	config.DB.Table("\"WastageLog\"").
		Where("\"hotelId\" = ? AND \"createdAt\" >= ?", hotelId, firstOfMonth).
		Select("COALESCE(SUM(\"costLost\"), 0)").Scan(&monthlyLoss)

	// 🚨 SMART VALUATION CALCULATOR (Prevents NaN and 0 values)
	var totalValuation float64
	config.DB.Raw(`
		SELECT COALESCE(SUM("InventoryItem"."currentStock" * CASE 
				WHEN "InventoryItem"."lastUnitPrice" > 0 THEN "InventoryItem"."lastUnitPrice"
				ELSE COALESCE((SELECT "unitPrice" FROM "StockLog" WHERE "inventoryItemId" = "InventoryItem".id ORDER BY "createdAt" DESC LIMIT 1), 0)
			END
		), 0)
		FROM "InventoryItem"
		WHERE "hotelId" = ?
	`, hotelId).Scan(&totalValuation)

	var lowStockCount int64
	config.DB.Model(&models.InventoryItem{}).Where("\"hotelId\" = ? AND \"currentStock\" <= \"lowStockAlert\"", hotelId).Count(&lowStockCount)

	type CategoryCount struct {
		Category string `json:"category"`
		Count    int    `json:"count"`
	}
	var categories []CategoryCount
	config.DB.Model(&models.InventoryItem{}).Select("category, count(id) as count").Where("\"hotelId\" = ?", hotelId).Group("category").Scan(&categories)

	c.JSON(200, gin.H{
		"todaysSpend":    todayCost,
		"monthlySpend":   monthlySpend,
		"monthlyLoss":    monthlyLoss,
		"totalValuation": totalValuation,
		"lowStockCount":  lowStockCount,
		"categories":     categories,
		"currentMonth":   now.Format("January 2006"),
	})
}

// =====================================
// 2. PAGINATED ITEMS FETCH
// =====================================
func GetInventoryItems(c *gin.Context) {
	hotelId := c.Query("hotelId")
	category := c.Query("category")
	search := c.Query("search")
	pageStr := c.Query("page")

	page := 1
	limit := 24
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	offset := (page - 1) * limit

	query := config.DB.Where("\"hotelId\" = ?", hotelId)

	if search != "" {
		query = query.Where("name ILIKE ? OR category ILIKE ?", "%"+search+"%", "%"+search+"%")
	} else if category == "LOW_STOCK" {
		query = query.Where("\"currentStock\" <= \"lowStockAlert\"")
	} else if category != "" && category != "ALL" {
		query = query.Where("category = ?", category)
	}

	var total int64
	query.Model(&models.InventoryItem{}).Count(&total)

	var items []models.InventoryItem
	if err := query.Order("name asc").Offset(offset).Limit(limit).Find(&items).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch items"})
		return
	}

	hasMore := int64(offset+limit) < total
	c.JSON(200, gin.H{"items": items, "hasMore": hasMore, "total": total})
}

// =====================================
// 3. RECEIVE BILL (FORDO)
// =====================================
func ReceiveInvoice(c *gin.Context) {
	ensureMigrated()
	var body struct {
		HotelID  string `json:"hotelId"`
		Supplier string `json:"supplier"`
		Items    []struct {
			Name          string  `json:"name"`
			Category      string  `json:"category"`
			Unit          string  `json:"unit"`
			QuantityAdded float64 `json:"quantityAdded"`
			TotalCost     float64 `json:"totalCost"`
			UnitPrice     float64 `json:"unitPrice"`
			LowStockAlert float64 `json:"lowStockAlert"`
		} `json:"items"`
	}
	c.BindJSON(&body)

	tx := config.DB.Begin()
	var totalInvoiceCost float64 = 0

	for _, reqItem := range body.Items {
		var item models.InventoryItem
		err := tx.Where("\"hotelId\" = ? AND name = ?", body.HotelID, reqItem.Name).First(&item).Error

		if err != nil {
			item = models.InventoryItem{
				ID:            generateInventoryID(),
				Name:          reqItem.Name,
				Category:      reqItem.Category,
				Unit:          reqItem.Unit,
				CurrentStock:  reqItem.QuantityAdded,
				LowStockAlert: reqItem.LowStockAlert,
				LastUnitPrice: reqItem.UnitPrice,
				HotelID:       body.HotelID,
			}
			tx.Create(&item)
		} else {
			item.CurrentStock += reqItem.QuantityAdded
			item.LastUnitPrice = reqItem.UnitPrice
			tx.Save(&item)
		}

		log := models.StockLog{
			ID:              generateLogID(),
			InventoryItemID: item.ID,
			QuantityAdded:   reqItem.QuantityAdded,
			UnitPrice:       reqItem.UnitPrice,
			TotalCost:       reqItem.TotalCost,
			Supplier:        body.Supplier,
			CreatedAt:       time.Now(),
		}
		tx.Create(&log)
		totalInvoiceCost += reqItem.TotalCost
	}

	tx.Commit()
	c.JSON(200, gin.H{"success": true, "totalCost": totalInvoiceCost})
}

// =====================================
// 4. EDIT & DELETE
// =====================================
func EditInventoryItem(c *gin.Context) {
	var body struct {
		ID            string  `json:"id"`
		Name          string  `json:"name"`
		Category      string  `json:"category"`
		Unit          string  `json:"unit"`
		LowStockAlert float64 `json:"lowStockAlert"`
	}
	c.BindJSON(&body)
	config.DB.Model(&models.InventoryItem{}).Where("id = ?", body.ID).Updates(map[string]interface{}{
		"name":          body.Name,
		"category":      body.Category,
		"unit":          body.Unit,
		"lowStockAlert": body.LowStockAlert,
	})
	c.JSON(200, gin.H{"success": true})
}

func DeleteInventoryItem(c *gin.Context) {
	id := c.Query("id")
	config.DB.Where("\"inventoryItemId\" = ?", id).Delete(&models.StockLog{})
	config.DB.Where("id = ?", id).Delete(&models.InventoryItem{})
	c.JSON(200, gin.H{"success": true})
}

// =====================================
// 5. WASTAGE & SPOILAGE ROOM
// =====================================
func ReportWastage(c *gin.Context) {
	var body struct {
		InventoryItemID string  `json:"inventoryItemId"`
		Quantity        float64 `json:"quantity"`
		Reason          string  `json:"reason"`
		HotelID         string  `json:"hotelId"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Data"})
		return
	}

	var item models.InventoryItem
	if err := config.DB.Where("id = ?", body.InventoryItemID).First(&item).Error; err != nil {
		c.JSON(404, gin.H{"error": "Item not found"})
		return
	}

	costLost := body.Quantity * item.LastUnitPrice
	item.CurrentStock -= body.Quantity
	if item.CurrentStock < 0 {
		item.CurrentStock = 0
	}

	tx := config.DB.Begin()
	tx.Save(&item)

	wastage := models.WastageLog{
		ID:              generateLogID(),
		InventoryItemID: item.ID,
		ItemName:        item.Name,
		Quantity:        body.Quantity,
		CostLost:        costLost,
		Reason:          body.Reason,
		HotelID:         body.HotelID,
		CreatedAt:       time.Now(),
	}
	tx.Create(&wastage)
	tx.Commit()

	c.JSON(200, gin.H{"success": true, "newStock": item.CurrentStock, "costLost": costLost})
}

func GetWastageLogs(c *gin.Context) {
	hotelId := c.Query("hotelId")
	var logs []models.WastageLog
	config.DB.Where("\"hotelId\" = ?", hotelId).Order("\"createdAt\" desc").Find(&logs)
	c.JSON(200, logs)
}

func CleanWastageRoom(c *gin.Context) {
	hotelId := c.Query("hotelId")
	config.DB.Where("\"hotelId\" = ?", hotelId).Delete(&models.WastageLog{})
	c.JSON(200, gin.H{"success": true})
}

// =====================================
// 6. DAILY USAGE (CLOSING STOCK)
// =====================================
func RecordBulkUsage(c *gin.Context) {
	ensureMigrated()
	var body struct {
		HotelID string `json:"hotelId"`
		Usages  []struct {
			ID           string  `json:"id"`
			QuantityUsed float64 `json:"quantityUsed"`
		} `json:"usages"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Data"})
		return
	}

	tx := config.DB.Begin()

	for _, usage := range body.Usages {
		if usage.QuantityUsed <= 0 {
			continue
		}

		var item models.InventoryItem
		if err := tx.Where("id = ? AND \"hotelId\" = ?", usage.ID, body.HotelID).First(&item).Error; err == nil {

			// 🚨 STRICT VALIDATION: Blocks negative inventory
			if usage.QuantityUsed > item.CurrentStock {
				tx.Rollback()
				c.JSON(400, gin.H{"error": "Insufficient stock", "itemName": item.Name, "available": item.CurrentStock})
				return
			}

			costUsed := usage.QuantityUsed * item.LastUnitPrice
			item.CurrentStock -= usage.QuantityUsed
			tx.Save(&item)

			usageLog := models.UsageLog{
				ID:              generateLogID(),
				InventoryItemID: item.ID,
				ItemName:        item.Name,
				QuantityUsed:    usage.QuantityUsed,
				CostUsed:        costUsed,
				HotelID:         body.HotelID,
				CreatedAt:       time.Now(),
			}
			tx.Create(&usageLog)
		}
	}

	tx.Commit()
	c.JSON(200, gin.H{"success": true})
}

// =====================================
// =====================================
// 7. ENTERPRISE REPORTS & ANALYTICS
// =====================================
func GetInventoryAnalytics(c *gin.Context) {
	hotelId := c.Query("hotelId")
	timeframe := c.Query("timeframe") // "1m", "3m", "6m", "1y"

	now := time.Now()
	var startDate time.Time

	switch timeframe {
	case "3m":
		startDate = now.AddDate(0, -3, 0)
	case "6m":
		startDate = now.AddDate(0, -6, 0)
	case "1y":
		startDate = now.AddDate(-1, 0, 0)
	default:
		startDate = now.AddDate(0, -1, 0) // Default: Last 1 Month
	}

	var totalSpend float64
	config.DB.Table("\"StockLog\"").
		Joins("JOIN \"InventoryItem\" on \"InventoryItem\".id = \"StockLog\".\"inventoryItemId\"").
		Where("\"InventoryItem\".\"hotelId\" = ? AND \"StockLog\".\"createdAt\" >= ?", hotelId, startDate).
		Select("COALESCE(SUM(\"StockLog\".\"totalCost\"), 0)").Scan(&totalSpend)

	var totalLoss float64
	config.DB.Table("\"WastageLog\"").
		Where("\"hotelId\" = ? AND \"createdAt\" >= ?", hotelId, startDate).
		Select("COALESCE(SUM(\"costLost\"), 0)").Scan(&totalLoss)

	// 🚨 FIX 1: IST Timezone Correction for Monthly Graph
	type MonthTrend struct {
		Month string  `json:"month" gorm:"column:month"`
		Total float64 `json:"total" gorm:"column:total"`
	}
	var monthlyTrends []MonthTrend
	config.DB.Raw(`
		SELECT TO_CHAR("StockLog"."createdAt" AT TIME ZONE 'Asia/Kolkata', 'Mon YYYY') as "month", COALESCE(SUM("StockLog"."totalCost"), 0) as "total"
		FROM "StockLog"
		JOIN "InventoryItem" on "InventoryItem".id = "StockLog"."inventoryItemId"
		WHERE "InventoryItem"."hotelId" = ? AND "StockLog"."createdAt" >= ?
		GROUP BY TO_CHAR("StockLog"."createdAt" AT TIME ZONE 'Asia/Kolkata', 'Mon YYYY'), DATE_TRUNC('month', "StockLog"."createdAt" AT TIME ZONE 'Asia/Kolkata')
		ORDER BY DATE_TRUNC('month', "StockLog"."createdAt" AT TIME ZONE 'Asia/Kolkata') ASC
	`, hotelId, startDate).Scan(&monthlyTrends)

	// 🚨 FIX 2: IST Timezone Correction for Daily Graph
	type DailyTrend struct {
		Date  time.Time `json:"date" gorm:"column:date"`
		Total float64   `json:"total" gorm:"column:total"`
	}
	var dailyTrends []DailyTrend
	config.DB.Raw(`
		SELECT DATE("StockLog"."createdAt" AT TIME ZONE 'Asia/Kolkata') as "date", COALESCE(SUM("StockLog"."totalCost"), 0) as "total"
		FROM "StockLog"
		JOIN "InventoryItem" on "InventoryItem".id = "StockLog"."inventoryItemId"
		WHERE "InventoryItem"."hotelId" = ? AND "StockLog"."createdAt" >= ?
		GROUP BY DATE("StockLog"."createdAt" AT TIME ZONE 'Asia/Kolkata')
		ORDER BY DATE("StockLog"."createdAt" AT TIME ZONE 'Asia/Kolkata') ASC
	`, hotelId, startDate).Scan(&dailyTrends)

	// 🚨 FIX 3: Strict Struct Mapping to ensure Supplier UI works
	type SupplierStat struct {
		Supplier  string  `json:"supplier" gorm:"column:supplier"`
		TotalCost float64 `json:"totalCost" gorm:"column:totalCost"`
		BillCount int     `json:"billCount" gorm:"column:billCount"`
	}
	var suppliers []SupplierStat
	config.DB.Table("\"StockLog\"").
		Select("COALESCE(NULLIF(\"StockLog\".supplier, ''), 'Local Market') as \"supplier\", SUM(\"StockLog\".\"totalCost\") as \"totalCost\", COUNT(\"StockLog\".id) as \"billCount\"").
		Joins("JOIN \"InventoryItem\" on \"InventoryItem\".id = \"StockLog\".\"inventoryItemId\"").
		Where("\"InventoryItem\".\"hotelId\" = ? AND \"StockLog\".\"createdAt\" >= ?", hotelId, startDate).
		Group("COALESCE(NULLIF(\"StockLog\".supplier, ''), 'Local Market')").
		Order("\"totalCost\" DESC").
		Scan(&suppliers)

	type Bill struct {
		ID        string    `json:"id"`
		Date      time.Time `json:"date" gorm:"column:date"`
		ItemName  string    `json:"itemName" gorm:"column:itemName"`
		Quantity  float64   `json:"quantity" gorm:"column:quantity"`
		Unit      string    `json:"unit" gorm:"column:unit"`
		TotalCost float64   `json:"totalCost" gorm:"column:totalCost"`
		UnitPrice float64   `json:"unitPrice" gorm:"column:unitPrice"`
		Supplier  string    `json:"supplier" gorm:"column:supplier"`
	}
	var recentBills []Bill
	config.DB.Table("\"StockLog\"").
		Select("\"StockLog\".id, \"StockLog\".\"createdAt\" as \"date\", \"InventoryItem\".name as \"itemName\", \"StockLog\".\"quantityAdded\" as \"quantity\", \"InventoryItem\".unit, \"StockLog\".\"totalCost\", \"StockLog\".\"unitPrice\", COALESCE(NULLIF(\"StockLog\".supplier, ''), 'Local Market') as \"supplier\"").
		Joins("JOIN \"InventoryItem\" on \"InventoryItem\".id = \"StockLog\".\"inventoryItemId\"").
		Where("\"InventoryItem\".\"hotelId\" = ? AND \"StockLog\".\"createdAt\" >= ?", hotelId, startDate).
		Order("\"StockLog\".\"createdAt\" DESC").
		Limit(10).
		Scan(&recentBills)

	c.JSON(200, gin.H{
		"timeframe":     timeframe,
		"totalSpend":    totalSpend,
		"totalLoss":     totalLoss,
		"monthlyTrends": monthlyTrends,
		"dailyTrends":   dailyTrends,
		"supplierStats": suppliers,
		"recentBills":   recentBills,
	})
}
