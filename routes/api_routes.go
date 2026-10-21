package routes

import (
	"delivery-backend/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	// ==========================================
	// 🍔 MENU & ADMIN CATEGORIES
	// ==========================================

	// Customer Menu Routes (Uses Redis Cache)
	menu := r.Group("/api/menu")
	{
		// 🚨 NEW GLOBAL SEARCH ROUTE ADDED HERE!
		menu.GET("/search", controllers.SearchGlobalMenu)

		menu.GET("", controllers.GetMenu)
		menu.PATCH("", controllers.UpdateBulkPrices)
		menu.POST("", controllers.CreateMenuItem)
	}

	// Enterprise Admin Routes (Dual-Pane Lazy Loading)
	r.GET("/api/admin/categories", controllers.GetCategoriesOnly)
	r.GET("/api/admin/categories/:categoryId/items", controllers.GetItemsByCategory)

	// Category Management
	r.POST("/api/categories", controllers.CreateCategory)
	r.PUT("/api/categories/:id", controllers.UpdateCategory) // 🚨 FIX: Added missing PUT route for category update (name + imageUrl)
	r.DELETE("/api/categories/:id", controllers.DeleteCategory)

	// Individual Food Item Management
	items := r.Group("/api/items")
	{
		items.PUT("/:id", controllers.UpdateSingleMenuItem)
		items.PATCH("/:id", controllers.UpdateSingleMenuItem) // Support both PUT and PATCH!
		items.DELETE("/:id", controllers.DeleteSingleMenuItem)
	}

	// ==========================================
	// 🖼️ ASSET LIBRARY (GLOBAL)
	// ==========================================

	// 🚨 THE NEW ROUTE: Restaurant Managers fetching HQ Assets
	r.GET("/api/assets", controllers.GetGlobalAssets)

	// ==========================================
	// 🏢 CORE HOTEL & AUTH
	// ==========================================

	// Setup & Auth
	r.POST("/api/setup-hotel", controllers.SetupHotel)
	r.POST("/api/customer/auth", controllers.HandleAuth)

	// Hotel Info
	hotel := r.Group("/api/hotel")
	{
		hotel.GET("", controllers.GetHotel)
		hotel.POST("/verify-kiosk", controllers.VerifyKioskPin)
		// 🚨 THE MISSING ROUTE THAT FIXES THE 404:
		hotel.PATCH("", controllers.UpdateHotel)
		// 🚨 NEW ROUTE ADDED HERE:

	}

	// ==========================================
	// 📦 INVENTORY & OPERATIONS
	// ==========================================

	inventory := r.Group("/api/inventory")
	{
		inventory.GET("/summary", controllers.GetInventorySummary)
		inventory.GET("/items", controllers.GetInventoryItems)

		// 🚨 THE MISSING ROUTE ADDED HERE!
		inventory.GET("/analytics", controllers.GetInventoryAnalytics)

		inventory.POST("/invoice", controllers.ReceiveInvoice)
		inventory.PATCH("", controllers.EditInventoryItem)
		inventory.DELETE("", controllers.DeleteInventoryItem)

		// 🚨 WASTAGE ROUTES
		inventory.POST("/wastage", controllers.ReportWastage)
		inventory.GET("/wastage", controllers.GetWastageLogs)
		inventory.DELETE("/wastage/clean", controllers.CleanWastageRoom)

		// 🚨 USAGE ROUTE
		inventory.POST("/usage", controllers.RecordBulkUsage)
	}

	// YOUPI PG server-to-server payment confirmation webhook
	r.POST("/api/payments/youpi/webhook", controllers.YoupiWebhook)

	// ==========================================
	// 🛒 ORDERS & REVENUE
	// ==========================================

	orders := r.Group("/api/orders")
	{
		orders.GET("", controllers.GetOrders)
		orders.POST("", controllers.CreateOrder)
		orders.PATCH("/:id", controllers.UpdateOrderStatus)

		// 🚨 ADD THIS EMERGENCY WIPE ROUTE HERE:
		orders.GET("/cleanup", controllers.EmergencyCleanupKioskOrders)
	}

	r.GET("/api/revenue", controllers.GetRevenueDashboard)

	// ==========================================
	// 📢 MARKETING
	// ==========================================

	marketing := r.Group("/api/marketing")
	{
		marketing.GET("", controllers.GetMarketingData)
		marketing.POST("", controllers.UpdateMarketing)
		// 🚨 ADD THIS NEW ROUTE:
		marketing.GET("/campaigns", controllers.GetActiveCampaigns)
	}

	// ==========================================
	// 🪑 TABLES & FLOOR PLAN
	// ==========================================

	tables := r.Group("/api/tables")
	{
		tables.POST("", controllers.CreateTable)
		tables.DELETE("/:id", controllers.DeleteTable)
	}

	floorPlan := r.Group("/api/floor-plan")
	{
		floorPlan.GET("", controllers.GetFloorPlan)
		floorPlan.PATCH("/edit-seats", controllers.EditSeats)
	}
	r.GET("/api/kiosk/settings", controllers.GetKioskSettings)
	r.PATCH("/api/kiosk/settings", controllers.UpdateKioskSettings)

	// ==========================================
	// 🚀 GROWTH & UPSELL ENGINE
	// ==========================================
	
	upsells := r.Group("/api/admin/upsells")
	{
		upsells.GET("", controllers.GetUpsells)
		upsells.POST("", controllers.CreateUpsell)
		upsells.PUT("/:id", controllers.UpdateUpsellStatus)
		upsells.DELETE("/:id", controllers.DeleteUpsell)
	}
	
	// Public Customer Route
	r.GET("/api/upsells/active", controllers.GetActiveUpsellsForCustomer)
}
