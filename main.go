package main

import (
	"delivery-backend/config"
	"delivery-backend/modules/superadmin" // 🚨 IMPORT HQ MODULE
	"delivery-backend/routes"
	"fmt" // 🚨 Needed for logs
	"log" // 🚨 Added for .env logging

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"  // 🚨 ADDED TO LOAD .env FILE
	"github.com/robfig/cron/v3" // 🚨 IMPORT CRON
)

func main() {
	// 🚨 THE CRUCIAL FIX: Force Go to read the .env file!
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️ Warning: No .env file found. Falling back to system variables.")
	}

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		// 🚨 Added Port 3005 for HQ Admin!
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:3001", "http://localhost:3005", "https://rstaurent-frontend.vercel.app", "https://super-admin-frontend-five.vercel.app"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "Accept", "X-Super-Admin-Email", "X-HQ-Secret-Key", "X-Gateway-Signature", "X-Gateway-Event", "X-Gateway-Delivery-Id", "X-Gateway-Timestamp"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Connect to Database
	config.ConnectDatabase()

	// Setup Standard Routes (Hotels & Customers)
	routes.SetupRoutes(r)

	// 🚨 Setup Super Admin (HQ) Routes
	superadmin.RegisterRoutes(r)

	// 🚨 START THE NIGHTLY WORKER SAFELY
	c := cron.New()

	// Runs at 3:00 AM every day
	// Re-using the 'err' variable safely here
	_, err = c.AddFunc("0 3 * * *", superadmin.RunDailySnapshot)
	if err != nil {
		fmt.Println("❌ Failed to start Cron Job:", err)
	} else {
		c.Start()
		fmt.Println("🚀 HQ Nightly Snapshot Worker Active (Runs at 3:00 AM)")
	}

	// Run Server
	r.Run(":8080")
}
