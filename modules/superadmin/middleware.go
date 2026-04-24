package superadmin

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Isolated Security Lock
func RequireSuperAdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		adminEmail := c.GetHeader("X-Super-Admin-Email")
		secretKey := c.GetHeader("X-HQ-Secret-Key")

		expectedEmail := "admin@digitaldining.com"
		expectedSecret := "SUPER_SECRET_HQ_KEY_2026"

		if adminEmail != expectedEmail || secretKey != expectedSecret {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "ACCESS DENIED. Unauthorized Super Admin attempt.",
			})
			return
		}
		c.Next()
	}
}

// Add this below your existing GetGlobalDashboard function

func GetRestaurants(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 10 // Only load 10 restaurants at a time to save memory!
	offset := (page - 1) * limit

	var hotels []models.Hotel
	var totalHotels int64

	// Count total for pagination math
	config.DB.Model(&models.Hotel{}).Count(&totalHotels)

	// Fetch only the 10 requested restaurants
	config.DB.Order("\"createdAt\" desc").Limit(limit).Offset(offset).Find(&hotels)

	c.JSON(200, gin.H{
		"success":     true,
		"restaurants": hotels,
		"hasMore":     int64(page*limit) < totalHotels,
		"totalPages":  (totalHotels + int64(limit) - 1) / int64(limit),
	})
}
