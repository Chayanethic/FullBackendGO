package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"fmt" // 🚨 ADDED FMT
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// GET: Fetch Revenue Dashboard
func GetRevenue(c *gin.Context) {
	hotelId := c.Query("hotelId")
	if hotelId == "" {
		c.JSON(400, gin.H{"error": "Missing hotelId"})
		return
	}

	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	isDownload := c.Query("download") == "true"

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	var liveRevenue, todaysRevenue, allTimeRevenue float64

	// 1. LIVE REVENUE
	config.DB.Model(&models.Order{}).
		Where("\"hotelId\" = ? AND status != ?", hotelId, "COMPLETED").
		Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&liveRevenue)

	// 2. TODAY'S REVENUE
	today := time.Now().Truncate(24 * time.Hour)
	config.DB.Model(&models.Order{}).
		Where("\"hotelId\" = ? AND status = ? AND \"createdAt\" >= ?", hotelId, "COMPLETED", today).
		Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&todaysRevenue)

	// 3. ALL-TIME REVENUE
	config.DB.Model(&models.Order{}).
		Where("\"hotelId\" = ? AND status = ?", hotelId, "COMPLETED").
		Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&allTimeRevenue)

	// 4. TRANSACTION FILTERING
	query := config.DB.Model(&models.Order{}).Where("\"hotelId\" = ? AND status = ?", hotelId, "COMPLETED")

	if startDate != "" && endDate != "" {
		start, _ := time.Parse(time.RFC3339, startDate)
		end, _ := time.Parse(time.RFC3339, endDate)
		end = end.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		query = query.Where("\"createdAt\" >= ? AND \"createdAt\" <= ?", start, end)
	}

	// 5. GET TOTAL COUNT
	var totalTransactions int64
	query.Count(&totalTransactions)

	// 6. FETCH PAGINATED
	var transactions []models.Order
	if !isDownload {
		query = query.Offset((page - 1) * limit).Limit(limit)
	}

	query.Order("\"createdAt\" desc").Find(&transactions)

	c.JSON(200, gin.H{
		"liveRevenue":       liveRevenue,
		"todaysRevenue":     todaysRevenue,
		"allTimeRevenue":    allTimeRevenue,
		"transactions":      transactions,
		"hasMore":           (int64(page*limit) < totalTransactions) && !isDownload,
		"totalTransactions": totalTransactions,
	})
}

// POST: Setup Hotel & User Onboarding
// POST: Setup Hotel & User Onboarding
func SetupHotel(c *gin.Context) {
	// Force No Cache
	c.Header("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")

	var body struct {
		Email string `json:"email"`
	}
	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid Data"})
		return
	}
	if body.Email == "" {
		c.JSON(400, gin.H{"error": "Email is required"})
		return
	}

	defaultHotelName := strings.Split(body.Email, "@")[0] + "'s Hotel"

	// 🚨 STEP 1: FIND OR CREATE THE HOTEL
	var hotel models.Hotel
	// Check if the hotel already exists for this email
	hotelResult := config.DB.Where("\"ownerEmail\" = ?", body.Email).First(&hotel)

	if hotelResult.Error != nil {
		// Hotel DOES NOT exist, so let's create it securely
		hotel = models.Hotel{
			ID:         uuid.New().String(),
			Name:       defaultHotelName,
			OwnerEmail: body.Email,
		}
		if err := config.DB.Create(&hotel).Error; err != nil {
			c.JSON(500, gin.H{"error": "Database rejected new Hotel", "details": err.Error()})
			return
		}
	}

	// 🚨 STEP 2: FIND OR CREATE THE USER
	var user models.User
	userResult := config.DB.Where("email = ?", body.Email).First(&user)

	if userResult.Error != nil {
		// User DOES NOT exist, create them and link the hotel
		user = models.User{
			ID:      uuid.New().String(),
			Email:   body.Email,
			Role:    "HOTEL_ADMIN",
			HotelID: &hotel.ID,
		}
		if err := config.DB.Create(&user).Error; err != nil {
			c.JSON(500, gin.H{"error": "Database rejected new User", "details": err.Error()})
			return
		}
	} else {
		// User DOES exist. Let's make sure they are linked to the hotel!
		if user.HotelID == nil || *user.HotelID != hotel.ID {
			if err := config.DB.Model(&user).Update("\"hotelId\"", hotel.ID).Error; err != nil {
				c.JSON(500, gin.H{"error": "Failed to link Hotel to User", "details": err.Error()})
				return
			}
		}
	}

	// 🚨 STEP 3: SEND SUCCESS
	fmt.Println("🔥 GO IS SENDING ID TO FRONTEND:", hotel.ID)

	c.JSON(200, gin.H{
		"success": true,
		"hotelId": hotel.ID,
		"hotel":   gin.H{"id": hotel.ID},
	})
}
