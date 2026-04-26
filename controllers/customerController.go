package controllers

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// 🚨 FAST2SMS PREMIUM CUSTOM MESSAGE INTEGRATION
func sendFast2SmsOTP(phone string, otpCode string, customerName string) error {
	apiKey := os.Getenv("FAST2SMS_API_KEY")

	if apiKey == "" {
		fmt.Printf("⚠️ NO FAST2SMS_API_KEY FOUND. Simulated SMS to %s: OTP is %s\n", phone, otpCode)
		return nil
	}

	apiURL := "https://www.fast2sms.com/dev/bulkV2"

	firstName := strings.Split(customerName, " ")[0]
	if firstName == "" {
		firstName = "Customer"
	}
	customMessage := fmt.Sprintf("Dear %s, %s is your secure OTP for logging into the Dine-In Menu. This code is valid for 10 minutes. Please do not share this with anyone.", firstName, otpCode)

	data := url.Values{}
	data.Set("route", "q")
	data.Set("message", customMessage)
	data.Set("numbers", phone)
	data.Set("flash", "0")

	req, err := http.NewRequest("POST", apiURL, strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}

	req.Header.Add("authorization", apiKey)
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, _ := io.ReadAll(res.Body)
	fmt.Println("🚀 Fast2SMS Response:", string(body))

	// 🚨 SMART FIX: Read the JSON response from Fast2SMS to see if they blocked us!
	var fast2smsRes map[string]interface{}
	if err := json.Unmarshal(body, &fast2smsRes); err == nil {
		// Fast2SMS returns "return": false if the SMS fails (like the ₹100 error)
		if success, ok := fast2smsRes["return"].(bool); ok && !success {
			errorMessage := "Failed to send SMS via provider."
			if msg, ok := fast2smsRes["message"].(string); ok {
				errorMessage = msg // Grab the exact error ("You need to complete one transaction...")
			}
			return fmt.Errorf(errorMessage)
		}
	}

	return nil
}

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
		otp := fmt.Sprintf("%06d", rand.Intn(900000)+100000)
		expiresAt := time.Now().Add(10 * time.Minute)

		var otpRecord models.OtpCode
		err := config.DB.Where("phone = ?", body.Phone).First(&otpRecord).Error

		if err != nil {
			otpRecord = models.OtpCode{
				ID:        uuid.New().String(),
				Phone:     body.Phone,
				Code:      otp,
				ExpiresAt: expiresAt,
			}
			if createErr := config.DB.Create(&otpRecord).Error; createErr != nil {
				c.JSON(500, gin.H{"error": "Failed to save OTP to database", "details": createErr.Error()})
				return
			}
		} else {
			config.DB.Model(&otpRecord).Updates(map[string]interface{}{
				"code":      otp,
				"expiresAt": expiresAt,
			})
		}

		// 🚨 TRIGGER PREMIUM FAST2SMS
		smsErr := sendFast2SmsOTP(body.Phone, otp, body.Name)
		if smsErr != nil {
			// Now if Fast2SMS blocks us, the frontend gets a 500 error and shows a Toast!
			c.JSON(500, gin.H{"error": smsErr.Error()})
			return
		}

		if os.Getenv("FAST2SMS_API_KEY") == "" {
			c.JSON(200, gin.H{"success": true, "testOtp": otp})
		} else {
			c.JSON(200, gin.H{"success": true})
		}

		return
	}

	// ==========================================
	// 2. VERIFY OTP
	// ==========================================
	if body.Action == "VERIFY_OTP" {
		var record models.OtpCode
		result := config.DB.Where("phone = ?", body.Phone).First(&record)

		if result.Error != nil || record.Code != body.Code || time.Now().After(record.ExpiresAt) {
			c.JSON(400, gin.H{"error": "Invalid or expired OTP"})
			return
		}

		var customer models.Customer
		custErr := config.DB.Where("phone = ?", body.Phone).First(&customer).Error

		if custErr != nil {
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
			if body.Name != "" && customer.Name != body.Name {
				config.DB.Model(&customer).Update("name", body.Name)
				customer.Name = body.Name
			}
		}

		config.DB.Where("phone = ?", body.Phone).Delete(&models.OtpCode{})

		c.JSON(200, gin.H{"success": true, "customer": customer})
		return
	}

	c.JSON(400, gin.H{"error": "Invalid action"})
}
