package controllers

import (
	"net/http"
	"time"
	"warehouse-api/database"
	"warehouse-api/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetInboundOrders returns list of inbound orders
func GetInboundOrders(c *gin.Context) {
	var orders []models.InboundOrder
	query := database.DB.Preload("Supplier").Preload("Items.Product")

	// Filter by status
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Order("created_at DESC").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch inbound orders"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// GetInboundOrder returns a single inbound order
func GetInboundOrder(c *gin.Context) {
	id := c.Param("id")
	var order models.InboundOrder

	if err := database.DB.Preload("Supplier").
		Preload("Items.Product").
		First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Inbound order not found"})
		return
	}

	c.JSON(http.StatusOK, order)
}

// CreateInboundOrder creates a new inbound order
func CreateInboundOrder(c *gin.Context) {
	var order models.InboundOrder
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	order.CreatedBy = userID.(uint)
	order.Status = "pending"

	if err := database.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create inbound order"})
		return
	}

	// Load relations
	database.DB.Preload("Supplier").Preload("Items.Product").First(&order, order.ID)

	c.JSON(http.StatusCreated, order)
}

// UpdateInboundOrder updates an existing inbound order
func UpdateInboundOrder(c *gin.Context) {
	id := c.Param("id")
	var order models.InboundOrder

	if err := database.DB.First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Inbound order not found"})
		return
	}

	// Don't allow updates if already completed
	if order.Status == "completed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot update completed order"})
		return
	}

	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update inbound order"})
		return
	}

	c.JSON(http.StatusOK, order)
}

// ReceiveInboundOrder processes receiving of inbound order items
func ReceiveInboundOrder(c *gin.Context) {
	id := c.Param("id")
	
	var req struct {
		Items []struct {
			ItemID     uint   `json:"item_id" binding:"required"`
			Quantity   int    `json:"quantity" binding:"required,gt=0"`
			LocationID uint   `json:"location_id" binding:"required"`
			BatchNumber string `json:"batch_number"`
			ExpiryDate  *time.Time `json:"expiry_date"`
		} `json:"items" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// Get inbound order
		var order models.InboundOrder
		if err := tx.Preload("Items").First(&order, id).Error; err != nil {
			return err
		}

		if order.Status == "completed" {
			return gorm.ErrInvalidData
		}

		// Process each item
		for _, item := range req.Items {
			var orderItem models.InboundOrderItem
			if err := tx.First(&orderItem, item.ItemID).Error; err != nil {
				return err
			}

			// Update received quantity
			orderItem.ReceivedQty += item.Quantity
			if item.BatchNumber != "" {
				orderItem.BatchNumber = item.BatchNumber
			}
			if item.ExpiryDate != nil {
				orderItem.ExpiryDate = item.ExpiryDate
			}
			
			if err := tx.Save(&orderItem).Error; err != nil {
				return err
			}

			// Update inventory
			var inventory models.Inventory
			err := tx.Where("product_id = ? AND location_id = ?", orderItem.ProductID, item.LocationID).
				First(&inventory).Error

			if err == gorm.ErrRecordNotFound {
				inventory = models.Inventory{
					ProductID:   orderItem.ProductID,
					LocationID:  item.LocationID,
					Quantity:    item.Quantity,
					BatchNumber: item.BatchNumber,
					ExpiryDate:  item.ExpiryDate,
				}
				if err := tx.Create(&inventory).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			} else {
				inventory.Quantity += item.Quantity
				if err := tx.Save(&inventory).Error; err != nil {
					return err
				}
			}

			// Record stock movement
			movement := models.StockMovement{
				ProductID:     orderItem.ProductID,
				ToLocationID:  &item.LocationID,
				Quantity:      item.Quantity,
				MovementType:  "inbound",
				ReferenceType: "inbound_order",
				ReferenceID:   &order.ID,
				PerformedBy:   userID.(uint),
				PerformedAt:   time.Now(),
			}
			if err := tx.Create(&movement).Error; err != nil {
				return err
			}
		}

		// Check if all items are fully received
		var allReceived = true
		for _, item := range order.Items {
			var updated models.InboundOrderItem
			tx.First(&updated, item.ID)
			if updated.ReceivedQty < updated.ExpectedQty {
				allReceived = false
				break
			}
		}

		// Update order status
		if allReceived {
			order.Status = "completed"
			now := time.Now()
			order.ReceivedDate = &now
			order.ReceivedBy = &[]uint{userID.(uint)}[0]
		} else {
			order.Status = "receiving"
		}

		if err := tx.Save(&order).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to receive items"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Items received successfully"})
}

// GetSuppliers returns list of suppliers
func GetSuppliers(c *gin.Context) {
	var suppliers []models.Supplier
	query := database.DB

	if active := c.Query("is_active"); active != "" {
		query = query.Where("is_active = ?", active)
	}

	if err := query.Find(&suppliers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch suppliers"})
		return
	}

	c.JSON(http.StatusOK, suppliers)
}

// CreateSupplier creates a new supplier
func CreateSupplier(c *gin.Context) {
	var supplier models.Supplier
	if err := c.ShouldBindJSON(&supplier); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&supplier).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create supplier"})
		return
	}

	c.JSON(http.StatusCreated, supplier)
}

// UpdateSupplier updates an existing supplier
func UpdateSupplier(c *gin.Context) {
	id := c.Param("id")
	var supplier models.Supplier

	if err := database.DB.First(&supplier, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Supplier not found"})
		return
	}

	if err := c.ShouldBindJSON(&supplier); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Save(&supplier).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update supplier"})
		return
	}

	c.JSON(http.StatusOK, supplier)
}
