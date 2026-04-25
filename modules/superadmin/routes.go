package superadmin

import "github.com/gin-gonic/gin"

func RegisterRoutes(r *gin.Engine) {
	hqGroup := r.Group("/api/hq")
	hqGroup.Use(RequireSuperAdminAuth())
	{
		hqGroup.GET("/dashboard", GetGlobalDashboard)
		hqGroup.GET("/restaurants", GetRestaurants) // 🚨 NEW TARGETED ROUTE
		hqGroup.GET("/restaurants/:id/insights", GetRestaurantInsights)
		// Add inside your hqGroup:
		hqGroup.GET("/customers", GetCustomersHQ)
		hqGroup.GET("/customers/:id/insights", GetCustomerInsightsHQ)

		// 🚨 NEW ASSET LIBRARY ROUTES
		hqGroup.GET("/assets", GetAssets)
		hqGroup.POST("/assets", CreateAsset)
		hqGroup.DELETE("/assets/:id", DeleteAsset)
	}
}
