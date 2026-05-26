package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"encoding/json"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// 🚨 SUPABASE FIX: The 25-character Safe ID Generator
func generateSafeID() string {
	id := strings.ReplaceAll(uuid.New().String(), "-", "")
	return "c" + id[:24]
}

// ==========================================
// 🧑‍💻 ADMIN DASHBOARD ROUTES (Dual-Pane Architecture)
// ==========================================

// 1. Fetch ONLY Categories (Extremely Fast, No Items attached)
func GetCategoriesOnly(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "hotelId is required"})
		return
	}

	var categories []models.Category
	// Notice: We removed Preload("Items") so it loads in 1 millisecond!
	if err := config.DB.Where("\"hotelId\" = ?", hotelId).Order("name asc").Find(&categories).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch categories"})
		return
	}

	c.JSON(200, categories)
}

// 2. Fetch Items for strictly ONE Category (Triggered when Admin clicks a folder)
func GetItemsByCategory(c *gin.Context) {
	categoryId := c.Param("categoryId")
	if categoryId == "" {
		c.JSON(400, gin.H{"error": "categoryId is required"})
		return
	}

	var items []models.MenuItem
	if err := config.DB.Where("\"categoryId\" = ?", categoryId).Order("name asc").Find(&items).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to fetch items"})
		return
	}

	c.JSON(200, items)
}

// ==========================================
// 🍔 CUSTOMER ROUTE (Blazing Fast Redis Cache)
// ==========================================

// Fetches the entire menu at once for the Customer App
func GetMenu(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "hotelId is required"})
		return
	}

	cacheKey := "menu:" + hotelId

	// Try Redis First (Lightning Fast)
	if config.RedisClient != nil {
		cachedMenu, err := config.RedisClient.Get(config.Ctx, cacheKey).Result()
		if err == nil {
			var categories []models.Category
			json.Unmarshal([]byte(cachedMenu), &categories)
			c.JSON(200, categories)
			return
		}
	}

	// Fallback to Postgres
	var categories []models.Category
	config.DB.Preload("Items").Where("\"hotelId\" = ?", hotelId).Order("name asc").Find(&categories)

	// Save back to Redis
	if config.RedisClient != nil {
		menuBytes, _ := json.Marshal(categories)
		config.RedisClient.Set(config.Ctx, cacheKey, menuBytes, time.Hour)
	}

	c.JSON(200, categories)
}

// ==========================================
// 📝 CREATE, UPDATE, DELETE ROUTES
// ==========================================

func CreateCategory(c *gin.Context) {
	var newCategory models.Category
	if err := c.BindJSON(&newCategory); err != nil {
		c.JSON(400, gin.H{"error": "Invalid data"})
		return
	}

	if newCategory.ID == "" {
		newCategory.ID = generateSafeID() // Supabase safe
	}

	if err := config.DB.Create(&newCategory).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if config.RedisClient != nil {
		config.RedisClient.Del(config.Ctx, "menu:"+newCategory.HotelID)
	}

	c.JSON(201, newCategory)
}

// 🚨 NEW: Update Category (name + imageUrl)
func UpdateCategory(c *gin.Context) {
	id := c.Param("id")

	var body struct {
		Name     string `json:"name"`
		ImageUrl string `json:"imageUrl"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Data"})
		return
	}

	// 🚨 FIX: Use Select with explicit columns so empty strings are also saved (GORM Updates skips zero values)
	if err := config.DB.Model(&models.Category{}).Where("id = ?", id).
		Select("name", "imageUrl").
		Updates(map[string]interface{}{
			"name":     body.Name,
			"imageUrl": body.ImageUrl,
		}).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	// Fetch full category (includes hotelId) to bust Redis cache and return
	var category models.Category
	config.DB.Where("id = ?", id).First(&category)
	if category.HotelID != "" && config.RedisClient != nil {
		config.RedisClient.Del(config.Ctx, "menu:"+category.HotelID)
	}

	c.JSON(200, gin.H{"success": true, "category": category})
}

func CreateMenuItem(c *gin.Context) {
	var newItem models.MenuItem
	if err := c.BindJSON(&newItem); err != nil {
		c.JSON(400, gin.H{"error": "Invalid item data"})
		return
	}

	if newItem.ID == "" {
		newItem.ID = generateSafeID() // Supabase safe
	}

	if err := config.DB.Create(&newItem).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if newItem.HotelID != "" && config.RedisClient != nil {
		config.RedisClient.Del(config.Ctx, "menu:"+newItem.HotelID)
	}

	c.JSON(200, gin.H{"success": true, "item": newItem})
}

func UpdateSingleMenuItem(c *gin.Context) {
	id := c.Param("id")

	var body map[string]interface{}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Data"})
		return
	}

	config.DB.Model(&models.MenuItem{}).Where("id = ?", id).Updates(body)

	var item models.MenuItem
	config.DB.Select("\"hotelId\"").Where("id = ?", id).First(&item)

	if item.HotelID != "" && config.RedisClient != nil {
		config.RedisClient.Del(config.Ctx, "menu:"+item.HotelID)
	}

	// 🚨 Send back the updated item so React memory cache can save it!
	config.DB.Where("id = ?", id).First(&item)
	c.JSON(200, gin.H{"success": true, "item": item})
}

func DeleteCategory(c *gin.Context) {
	id := c.Param("id")

	var category models.Category
	if err := config.DB.Select("\"hotelId\"").Where("id = ?", id).First(&category).Error; err != nil {
		c.JSON(404, gin.H{"error": "Category not found"})
		return
	}

	// Delete items first, then category
	config.DB.Where("\"categoryId\" = ?", id).Delete(&models.MenuItem{})
	config.DB.Where("id = ?", id).Delete(&models.Category{})

	if category.HotelID != "" && config.RedisClient != nil {
		config.RedisClient.Del(config.Ctx, "menu:"+category.HotelID)
	}

	c.JSON(200, gin.H{"success": true})
}

func DeleteSingleMenuItem(c *gin.Context) {
	id := c.Param("id")

	var item models.MenuItem
	config.DB.Select("\"hotelId\"").Where("id = ?", id).First(&item)
	config.DB.Where("id = ?", id).Delete(&models.MenuItem{})

	if item.HotelID != "" && config.RedisClient != nil {
		config.RedisClient.Del(config.Ctx, "menu:"+item.HotelID)
	}

	c.JSON(200, gin.H{"success": true})
}

func UpdateBulkPrices(c *gin.Context) {
	var body struct {
		HotelID string            `json:"hotelId"`
		Items   []models.MenuItem `json:"items"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Data"})
		return
	}

	config.DB.Transaction(func(tx *gorm.DB) error {
		for _, item := range body.Items {
			if err := tx.Model(&models.MenuItem{}).Where("id = ?", item.ID).Update("\"deliveryPrice\"", item.DeliveryPrice).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if body.HotelID != "" && config.RedisClient != nil {
		config.RedisClient.Del(config.Ctx, "menu:"+body.HotelID)
	}

	c.JSON(200, gin.H{"success": true})
}

// controllers/menuController.go

// GetGlobalAssets fetches assets for Restaurant Managers to use in their menus
func GetGlobalAssets(c *gin.Context) {
	// We use the table name created by Superadmin
	type AssetLight struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		ImageUrl string `json:"imageUrl" gorm:"column:image_url"`
		Category string `json:"category"`
	}
	var assets []AssetLight

	// Heavy caching to keep DB bills low
	cacheKey := "global_menu_assets"
	if config.RedisClient != nil {
		cached, err := config.RedisClient.Get(config.Ctx, cacheKey).Result()
		if err == nil {
			c.Header("Content-Type", "application/json")
			c.String(200, cached)
			return
		}
	}

	// Only fetch necessary fields from the asset_images table
	config.DB.Table("asset_images").Select("id, name, image_url, category").Order("created_at desc").Find(&assets)

	response := gin.H{"success": true, "assets": assets}

	if config.RedisClient != nil {
		jsonBytes, _ := json.Marshal(response)
		config.RedisClient.Set(config.Ctx, cacheKey, jsonBytes, 24*time.Hour)
	}

	c.JSON(200, response)
}

func SearchGlobalMenu(c *gin.Context) {
	hotelId := c.Query("hotelId")
	q := c.Query("q")

	if hotelId == "" || q == "" {
		c.JSON(200, []models.MenuItem{})
		return
	}

	var items []models.MenuItem

	// 🚨 SMART DB OPTIMIZATION: ILIKE for case-insensitive search. LIMIT 15 to save bandwidth!
	config.DB.Where("\"hotelId\" = ? AND \"isAvailable\" = ? AND name ILIKE ?", hotelId, true, "%"+q+"%").
		Limit(15).
		Find(&items)

	c.JSON(200, items)
}