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
	config.DB.Model(&models.Customer{}).Count(&totalCustomers) // 🚨 COUNT UNIQUE CUSTOMERS
	config.DB.Model(&models.Order{}).Where("status != 'CANCELLED'").Count(&totalOrders)
	config.DB.Model(&models.Order{}).Where("status != 'CANCELLED'").Select("COALESCE(SUM(\"totalAmount\"), 0)").Scan(&totalRev)

	snapshot := PlatformSnapshot{
		Date:                time.Now(),
		TotalHotels:         totalHotels,
		TotalOrders:         totalOrders,
		TotalCustomers:      totalCustomers, // 🚨 SAVE METRIC
		GrossPlatformVolume: totalRev,
		OurCommission:       totalRev * 0.02,
		CreatedAt:           time.Now(),
	}

	config.DB.AutoMigrate(&PlatformSnapshot{})
	config.DB.Where(PlatformSnapshot{Date: snapshot.Date}).Assign(snapshot).FirstOrCreate(&snapshot)
	fmt.Println("✅ HQ Snapshot Saved.")
}
