package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"fmt"
	"math/rand"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func HandleAuth(c *gin.Context) {
	var body struct {
		Action string `json:"action"`
		Phone  string `json:"phone"`
		Name   string `json:"name"`
		Code   string `json:"code"`
	}

	if err := c.BindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid JSON"})
		return
	}

	// ==========================================
	// 1. SEND OTP
	// ==========================================
	if body.Action == "SEND_OTP" {
		otp := fmt.Sprintf("%04d", rand.Intn(9000)+1000)
		expiresAt := time.Now().Add(10 * time.Minute)

		// 🚨 SAFE UPSERT: Find existing OTP or create a new one without raw SQL clauses
		var otpRecord models.OtpCode
		err := config.DB.Where("phone = ?", body.Phone).First(&otpRecord).Error

		if err != nil {
			// Doesn't exist, create it!
			otpRecord = models.OtpCode{
				ID:        uuid.New().String(), // Generate ID just in case Prisma requires it
				Phone:     body.Phone,
				Code:      otp,
				ExpiresAt: expiresAt,
			}
			if createErr := config.DB.Create(&otpRecord).Error; createErr != nil {
				c.JSON(500, gin.H{"error": "Failed to save OTP to database", "details": createErr.Error()})
				return
			}
		} else {
			// Exists, update it!
			config.DB.Model(&otpRecord).Updates(map[string]interface{}{
				"code":      otp,
				"expiresAt": expiresAt, // Strict camelCase!
			})
		}

		fmt.Printf("📱 [SIMULATED SMS to %s]: Your Food OTP is %s\n", body.Phone, otp)

		c.JSON(200, gin.H{"success": true, "testOtp": otp})
		return
	}

	// ==========================================
	// 2. VERIFY OTP
	// ==========================================
	if body.Action == "VERIFY_OTP" {
		var record models.OtpCode
		result := config.DB.Where("phone = ?", body.Phone).First(&record)

		// Check if missing, wrong code, or expired
		if result.Error != nil || record.Code != body.Code || time.Now().After(record.ExpiresAt) {
			c.JSON(400, gin.H{"error": "Invalid or expired OTP"})
			return
		}

		// 🚨 SAFE UPSERT: Find or Create Customer
		var customer models.Customer
		custErr := config.DB.Where("phone = ?", body.Phone).First(&customer).Error

		if custErr != nil {
			// New customer!
			customer = models.Customer{
				ID:    uuid.New().String(),
				Phone: body.Phone,
				Name:  body.Name,
			}
			if err := config.DB.Create(&customer).Error; err != nil {
				c.JSON(500, gin.H{"error": "Failed to create customer", "details": err.Error()})
				return
			}
		} else {
			// Returning customer, update name if provided
			if body.Name != "" && customer.Name != body.Name {
				config.DB.Model(&customer).Update("name", body.Name)
				customer.Name = body.Name
			}
		}

		// Clean up: Delete the used OTP safely
		config.DB.Where("phone = ?", body.Phone).Delete(&models.OtpCode{})

		c.JSON(200, gin.H{"success": true, "customer": customer})
		return
	}

	c.JSON(400, gin.H{"error": "Invalid action"})
}
