package controllers

import (
	"net/http"
	"time"
	"warehouse-api/database"
	"warehouse-api/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetInventory returns list of inventory items
func GetInventory(c *gin.Context) {
	var inventories []models.Inventory
	query := database.DB.Preload("Product").Preload("Location")

	// Filter by product
	if productID := c.Query("product_id"); productID != "" {
		query = query.Where("product_id = ?", productID)
	}

	// Filter by location
	if locationID := c.Query("location_id"); locationID != "" {
		query = query.Where("location_id = ?", locationID)
	}

	if err := query.Find(&inventories).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch inventory"})
		return
	}

	c.JSON(http.StatusOK, inventories)
}

// GetInventorySummary returns inventory summary with stock levels
func GetInventorySummary(c *gin.Context) {
	var summary []struct {
		ProductID     uint    `json:"product_id"`
		ProductName   string  `json:"product_name"`
		SKU           string  `json:"sku"`
		TotalQuantity int     `json:"total_quantity"`
		MinStockLevel int     `json:"min_stock_level"`
		Status        string  `json:"status"`
	}

	query := `
		SELECT 
			p.id as product_id,
			p.name as product_name,
			p.sku,
			COALESCE(SUM(i.quantity), 0) as total_quantity,
			p.min_stock_level,
			CASE 
				WHEN COALESCE(SUM(i.quantity), 0) = 0 THEN 'out_of_stock'
				WHEN COALESCE(SUM(i.quantity), 0) <= p.min_stock_level THEN 'low_stock'
				ELSE 'in_stock'
			END as status
		FROM products p
		LEFT JOIN inventories i ON p.id = i.product_id AND i.deleted_at IS NULL
		WHERE p.deleted_at IS NULL AND p.is_active = true
		GROUP BY p.id, p.name, p.sku, p.min_stock_level
		ORDER BY p.name
	`

	if err := database.DB.Raw(query).Scan(&summary).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch inventory summary"})
		return
	}

	c.JSON(http.StatusOK, summary)
}

// AdjustInventory manually adjusts inventory quantity
func AdjustInventory(c *gin.Context) {
	var req struct {
		ProductID  uint   `json:"product_id" binding:"required"`
		LocationID uint   `json:"location_id" binding:"required"`
		Quantity   int    `json:"quantity" binding:"required"`
		Reason     string `json:"reason"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// Find or create inventory record
		var inventory models.Inventory
		err := tx.Where("product_id = ? AND location_id = ?", req.ProductID, req.LocationID).
			First(&inventory).Error

		if err != nil {
			if err == gorm.ErrRecordNotFound {
				// Create new inventory record
				inventory = models.Inventory{
					ProductID:  req.ProductID,
					LocationID: req.LocationID,
					Quantity:   req.Quantity,
				}
				if err := tx.Create(&inventory).Error; err != nil {
					return err
				}
			} else {
				return err
			}
		} else {
			// Update existing inventory
			inventory.Quantity = req.Quantity
			if err := tx.Save(&inventory).Error; err != nil {
				return err
			}
		}

		// Record stock movement
		movement := models.StockMovement{
			ProductID:      req.ProductID,
			ToLocationID:   &req.LocationID,
			Quantity:       req.Quantity,
			MovementType:   "adjustment",
			ReferenceType:  "adjustment",
			Notes:          req.Reason,
			PerformedBy:    userID.(uint),
			PerformedAt:    time.Now(),
		}
		if err := tx.Create(&movement).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to adjust inventory"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Inventory adjusted successfully"})
}

// TransferInventory transfers inventory between locations
func TransferInventory(c *gin.Context) {
	var req struct {
		ProductID      uint   `json:"product_id" binding:"required"`
		FromLocationID uint   `json:"from_location_id" binding:"required"`
		ToLocationID   uint   `json:"to_location_id" binding:"required"`
		Quantity       int    `json:"quantity" binding:"required,gt=0"`
		Notes          string `json:"notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// Check source inventory
		var fromInventory models.Inventory
		if err := tx.Where("product_id = ? AND location_id = ?", req.ProductID, req.FromLocationID).
			First(&fromInventory).Error; err != nil {
			return err
		}

		if fromInventory.Quantity < req.Quantity {
			return gorm.ErrInvalidData
		}

		// Decrease from source location
		fromInventory.Quantity -= req.Quantity
		if err := tx.Save(&fromInventory).Error; err != nil {
			return err
		}

		// Increase in destination location
		var toInventory models.Inventory
		err := tx.Where("product_id = ? AND location_id = ?", req.ProductID, req.ToLocationID).
			First(&toInventory).Error

		if err == gorm.ErrRecordNotFound {
			toInventory = models.Inventory{
				ProductID:  req.ProductID,
				LocationID: req.ToLocationID,
				Quantity:   req.Quantity,
			}
			if err := tx.Create(&toInventory).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else {
			toInventory.Quantity += req.Quantity
			if err := tx.Save(&toInventory).Error; err != nil {
				return err
			}
		}

		// Record stock movement
		movement := models.StockMovement{
			ProductID:      req.ProductID,
			FromLocationID: &req.FromLocationID,
			ToLocationID:   &req.ToLocationID,
			Quantity:       req.Quantity,
			MovementType:   "transfer",
			ReferenceType:  "transfer",
			Notes:          req.Notes,
			PerformedBy:    userID.(uint),
			PerformedAt:    time.Now(),
		}
		if err := tx.Create(&movement).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to transfer inventory"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Inventory transferred successfully"})
}

// GetStockMovements returns stock movement history
func GetStockMovements(c *gin.Context) {
	var movements []models.StockMovement
	query := database.DB.Preload("Product").
		Preload("FromLocation").
		Preload("ToLocation").
		Order("performed_at DESC")

	// Filter by product
	if productID := c.Query("product_id"); productID != "" {
		query = query.Where("product_id = ?", productID)
	}

	// Filter by movement type
	if movementType := c.Query("movement_type"); movementType != "" {
		query = query.Where("movement_type = ?", movementType)
	}

	// Limit results
	limit := 100
	if err := query.Limit(limit).Find(&movements).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch stock movements"})
		return
	}

	c.JSON(http.StatusOK, movements)
}
