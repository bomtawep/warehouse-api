package routes

import (
	"warehouse-api/controllers"
	"warehouse-api/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all application routes
func SetupRoutes(router *gin.Engine) {
	// Apply CORS middleware
	router.Use(middleware.CORSMiddleware())

	// Public routes
	public := router.Group("/api")
	{
		public.POST("/auth/login", controllers.Login)
		public.POST("/auth/register", controllers.Register)
	}

	// Protected routes - require authentication
	protected := router.Group("/api")
	protected.Use(middleware.AuthMiddleware())
	{
		// Auth
		protected.GET("/auth/me", controllers.GetCurrentUser)

		// Dashboard & Reports
		protected.GET("/dashboard/stats", controllers.GetDashboardStats)
		protected.GET("/dashboard/recent-movements", controllers.GetRecentMovements)
		protected.GET("/reports/low-stock", controllers.GetLowStockReport)
		protected.GET("/reports/inventory-value", controllers.GetInventoryValueReport)
		protected.GET("/reports/order-stats", controllers.GetOrderStats)

		// Categories
		protected.GET("/categories", controllers.GetCategories)
		protected.POST("/categories", middleware.RoleMiddleware("admin", "manager"), controllers.CreateCategory)
		protected.PUT("/categories/:id", middleware.RoleMiddleware("admin", "manager"), controllers.UpdateCategory)
		protected.DELETE("/categories/:id", middleware.RoleMiddleware("admin", "manager"), controllers.DeleteCategory)

		// Products
		protected.GET("/products", controllers.GetProducts)
		protected.GET("/products/:id", controllers.GetProduct)
		protected.GET("/products/:id/stock", controllers.GetProductStock)
		protected.POST("/products", middleware.RoleMiddleware("admin", "manager"), controllers.CreateProduct)
		protected.PUT("/products/:id", middleware.RoleMiddleware("admin", "manager"), controllers.UpdateProduct)
		protected.DELETE("/products/:id", middleware.RoleMiddleware("admin"), controllers.DeleteProduct)

		// Locations
		protected.GET("/locations", controllers.GetLocations)
		protected.GET("/locations/:id", controllers.GetLocation)
		protected.POST("/locations", middleware.RoleMiddleware("admin", "manager"), controllers.CreateLocation)
		protected.PUT("/locations/:id", middleware.RoleMiddleware("admin", "manager"), controllers.UpdateLocation)
		protected.DELETE("/locations/:id", middleware.RoleMiddleware("admin"), controllers.DeleteLocation)

		// Inventory
		protected.GET("/inventory", controllers.GetInventory)
		protected.GET("/inventory/summary", controllers.GetInventorySummary)
		protected.POST("/inventory/adjust", middleware.RoleMiddleware("admin", "manager"), controllers.AdjustInventory)
		protected.POST("/inventory/transfer", controllers.TransferInventory)
		protected.GET("/inventory/movements", controllers.GetStockMovements)

		// Suppliers
		protected.GET("/suppliers", controllers.GetSuppliers)
		protected.POST("/suppliers", middleware.RoleMiddleware("admin", "manager"), controllers.CreateSupplier)
		protected.PUT("/suppliers/:id", middleware.RoleMiddleware("admin", "manager"), controllers.UpdateSupplier)

		// Inbound Orders
		protected.GET("/inbound-orders", controllers.GetInboundOrders)
		protected.GET("/inbound-orders/:id", controllers.GetInboundOrder)
		protected.POST("/inbound-orders", middleware.RoleMiddleware("admin", "manager"), controllers.CreateInboundOrder)
		protected.PUT("/inbound-orders/:id", middleware.RoleMiddleware("admin", "manager"), controllers.UpdateInboundOrder)
		protected.POST("/inbound-orders/:id/receive", controllers.ReceiveInboundOrder)

		// Customers
		protected.GET("/customers", controllers.GetCustomers)
		protected.POST("/customers", middleware.RoleMiddleware("admin", "manager"), controllers.CreateCustomer)
		protected.PUT("/customers/:id", middleware.RoleMiddleware("admin", "manager"), controllers.UpdateCustomer)

		// Outbound Orders
		protected.GET("/outbound-orders", controllers.GetOutboundOrders)
		protected.GET("/outbound-orders/:id", controllers.GetOutboundOrder)
		protected.POST("/outbound-orders", middleware.RoleMiddleware("admin", "manager"), controllers.CreateOutboundOrder)
		protected.PUT("/outbound-orders/:id", middleware.RoleMiddleware("admin", "manager"), controllers.UpdateOutboundOrder)
		protected.POST("/outbound-orders/:id/pick", controllers.PickOutboundOrder)
		protected.POST("/outbound-orders/:id/ship", middleware.RoleMiddleware("admin", "manager"), controllers.ShipOutboundOrder)
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}
