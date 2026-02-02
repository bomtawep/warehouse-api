package controllers

import (
	"net/http"
	"warehouse-api/database"

	"github.com/gin-gonic/gin"
)

// GetDashboardStats returns dashboard statistics
func GetDashboardStats(c *gin.Context) {
	var stats struct {
		TotalProducts      int64   `json:"total_products"`
		TotalInventory     int     `json:"total_inventory"`
		LowStockProducts   int64   `json:"low_stock_products"`
		OutOfStockProducts int64   `json:"out_of_stock_products"`
		PendingInbound     int64   `json:"pending_inbound"`
		PendingOutbound    int64   `json:"pending_outbound"`
		TotalLocations     int64   `json:"total_locations"`
		TotalValue         float64 `json:"total_value"`
	}

	// Total products
	database.DB.Table("products").Where("is_active = ? AND deleted_at IS NULL", true).Count(&stats.TotalProducts)

	// Total inventory quantity
	database.DB.Table("inventories").
		Where("deleted_at IS NULL").
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&stats.TotalInventory)

	// Low stock products
	database.DB.Raw(`
		SELECT COUNT(*) FROM (
			SELECT p.id 
			FROM products p
			LEFT JOIN inventories i ON p.id = i.product_id AND i.deleted_at IS NULL
			WHERE p.deleted_at IS NULL AND p.is_active = true
			GROUP BY p.id, p.min_stock_level
			HAVING COALESCE(SUM(i.quantity), 0) > 0 
			AND COALESCE(SUM(i.quantity), 0) <= p.min_stock_level
		) AS low_stock
	`).Scan(&stats.LowStockProducts)

	// Out of stock products
	database.DB.Raw(`
		SELECT COUNT(*) FROM (
			SELECT p.id 
			FROM products p
			LEFT JOIN inventories i ON p.id = i.product_id AND i.deleted_at IS NULL
			WHERE p.deleted_at IS NULL AND p.is_active = true
			GROUP BY p.id
			HAVING COALESCE(SUM(i.quantity), 0) = 0
		) AS out_of_stock
	`).Scan(&stats.OutOfStockProducts)

	// Pending inbound orders
	database.DB.Table("inbound_orders").
		Where("status IN (?, ?) AND deleted_at IS NULL", "pending", "receiving").
		Count(&stats.PendingInbound)

	// Pending outbound orders
	database.DB.Table("outbound_orders").
		Where("status IN (?, ?, ?) AND deleted_at IS NULL", "pending", "picking", "packing").
		Count(&stats.PendingOutbound)

	// Total locations
	database.DB.Table("locations").Where("deleted_at IS NULL").Count(&stats.TotalLocations)

	// Total inventory value
	database.DB.Raw(`
		SELECT COALESCE(SUM(i.quantity * p.unit_price), 0) as total_value
		FROM inventories i
		JOIN products p ON i.product_id = p.id
		WHERE i.deleted_at IS NULL AND p.deleted_at IS NULL
	`).Scan(&stats.TotalValue)

	c.JSON(http.StatusOK, stats)
}

// GetRecentMovements returns recent stock movements
func GetRecentMovements(c *gin.Context) {
	limit := 20

	var movements []struct {
		ID            uint    `json:"id"`
		ProductName   string  `json:"product_name"`
		SKU           string  `json:"sku"`
		Quantity      int     `json:"quantity"`
		MovementType  string  `json:"movement_type"`
		FromLocation  *string `json:"from_location"`
		ToLocation    *string `json:"to_location"`
		PerformedAt   string  `json:"performed_at"`
		PerformedBy   string  `json:"performed_by"`
	}

	query := `
		SELECT 
			sm.id,
			p.name as product_name,
			p.sku,
			sm.quantity,
			sm.movement_type,
			fl.code as from_location,
			tl.code as to_location,
			sm.performed_at,
			u.username as performed_by
		FROM stock_movements sm
		JOIN products p ON sm.product_id = p.id
		LEFT JOIN locations fl ON sm.from_location_id = fl.id
		LEFT JOIN locations tl ON sm.to_location_id = tl.id
		LEFT JOIN users u ON sm.performed_by = u.id
		WHERE sm.deleted_at IS NULL
		ORDER BY sm.performed_at DESC
		LIMIT ?
	`

	database.DB.Raw(query, limit).Scan(&movements)

	c.JSON(http.StatusOK, movements)
}

// GetLowStockReport returns products with low or out of stock
func GetLowStockReport(c *gin.Context) {
	var report []struct {
		ProductID     uint    `json:"product_id"`
		SKU           string  `json:"sku"`
		ProductName   string  `json:"product_name"`
		CurrentStock  int     `json:"current_stock"`
		MinStockLevel int     `json:"min_stock_level"`
		ReorderPoint  int     `json:"reorder_point"`
		Status        string  `json:"status"`
	}

	query := `
		SELECT 
			p.id as product_id,
			p.sku,
			p.name as product_name,
			COALESCE(SUM(i.quantity), 0) as current_stock,
			p.min_stock_level,
			p.reorder_point,
			CASE 
				WHEN COALESCE(SUM(i.quantity), 0) = 0 THEN 'out_of_stock'
				WHEN COALESCE(SUM(i.quantity), 0) <= p.reorder_point THEN 'reorder_now'
				WHEN COALESCE(SUM(i.quantity), 0) <= p.min_stock_level THEN 'low_stock'
				ELSE 'in_stock'
			END as status
		FROM products p
		LEFT JOIN inventories i ON p.id = i.product_id AND i.deleted_at IS NULL
		WHERE p.deleted_at IS NULL AND p.is_active = true
		GROUP BY p.id, p.sku, p.name, p.min_stock_level, p.reorder_point
		HAVING COALESCE(SUM(i.quantity), 0) <= p.min_stock_level
		ORDER BY current_stock ASC, p.name
	`

	database.DB.Raw(query).Scan(&report)

	c.JSON(http.StatusOK, report)
}

// GetInventoryValueReport returns inventory value by category
func GetInventoryValueReport(c *gin.Context) {
	var report []struct {
		CategoryID   uint    `json:"category_id"`
		CategoryName string  `json:"category_name"`
		TotalQuantity int    `json:"total_quantity"`
		TotalValue   float64 `json:"total_value"`
		ProductCount int     `json:"product_count"`
	}

	query := `
		SELECT 
			c.id as category_id,
			c.name as category_name,
			COALESCE(SUM(i.quantity), 0) as total_quantity,
			COALESCE(SUM(i.quantity * p.unit_price), 0) as total_value,
			COUNT(DISTINCT p.id) as product_count
		FROM categories c
		LEFT JOIN products p ON c.id = p.category_id AND p.deleted_at IS NULL
		LEFT JOIN inventories i ON p.id = i.product_id AND i.deleted_at IS NULL
		WHERE c.deleted_at IS NULL
		GROUP BY c.id, c.name
		ORDER BY total_value DESC
	`

	database.DB.Raw(query).Scan(&report)

	c.JSON(http.StatusOK, report)
}

// GetOrderStats returns order statistics
func GetOrderStats(c *gin.Context) {
	var stats struct {
		InboundOrders struct {
			Pending   int64 `json:"pending"`
			Receiving int64 `json:"receiving"`
			Completed int64 `json:"completed"`
		} `json:"inbound_orders"`
		OutboundOrders struct {
			Pending  int64 `json:"pending"`
			Picking  int64 `json:"picking"`
			Packing  int64 `json:"packing"`
			Shipped  int64 `json:"shipped"`
			Delivered int64 `json:"delivered"`
		} `json:"outbound_orders"`
	}

	// Inbound order stats
	database.DB.Table("inbound_orders").
		Where("status = ? AND deleted_at IS NULL", "pending").
		Count(&stats.InboundOrders.Pending)
	database.DB.Table("inbound_orders").
		Where("status = ? AND deleted_at IS NULL", "receiving").
		Count(&stats.InboundOrders.Receiving)
	database.DB.Table("inbound_orders").
		Where("status = ? AND deleted_at IS NULL", "completed").
		Count(&stats.InboundOrders.Completed)

	// Outbound order stats
	database.DB.Table("outbound_orders").
		Where("status = ? AND deleted_at IS NULL", "pending").
		Count(&stats.OutboundOrders.Pending)
	database.DB.Table("outbound_orders").
		Where("status = ? AND deleted_at IS NULL", "picking").
		Count(&stats.OutboundOrders.Picking)
	database.DB.Table("outbound_orders").
		Where("status = ? AND deleted_at IS NULL", "packing").
		Count(&stats.OutboundOrders.Packing)
	database.DB.Table("outbound_orders").
		Where("status = ? AND deleted_at IS NULL", "shipped").
		Count(&stats.OutboundOrders.Shipped)
	database.DB.Table("outbound_orders").
		Where("status = ? AND deleted_at IS NULL", "delivered").
		Count(&stats.OutboundOrders.Delivered)

	c.JSON(http.StatusOK, stats)
}
