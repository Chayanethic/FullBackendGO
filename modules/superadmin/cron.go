package superadmin

import (
	"delivery-backend/config"
	"delivery-backend/models"
	"fmt"
	"time"
)

func RunDailySnapshot() {
	fmt.Println("🌙 HQ Worker: Calculating Platform Snapshot...")

	var totalHotels, totalOrders, totalCustomers int64
	var totalRev float64

	config.DB.Model(&models.Hotel{}).Count(&totalHotels)
	config.DB.Model(&models.Customer{}).Count(&totalCustomers)
	config.DB.Model(&models.Order{}).Where("status != 'CANCELLED'").Count(&totalOrders)
	config.DB.Model(&models.Order{}).Where("status != 'CANCELLED'").Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&totalRev)

	// 🚨 FIX: Truncate time so Manual Hard Refreshes update TODAY'S record securely
	today := time.Now().Truncate(24 * time.Hour)

	snapshot := PlatformSnapshot{
		Date:                today,
		TotalHotels:         totalHotels,
		TotalOrders:         totalOrders,
		TotalCustomers:      totalCustomers,
		GrossPlatformVolume: totalRev,
		OurCommission:       totalRev * 0.02,
		CreatedAt:           time.Now(),
	}

	config.DB.AutoMigrate(&PlatformSnapshot{})
	// 🚨 FIX: Assigns new data to today's date instead of duplicating
	config.DB.Where(PlatformSnapshot{Date: today}).Assign(snapshot).FirstOrCreate(&snapshot)
	fmt.Println("✅ HQ Snapshot Saved & Updated.")
}
