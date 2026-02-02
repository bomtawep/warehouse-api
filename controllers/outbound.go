package controllers

import (
	"net/http"
	"time"
	"warehouse-api/database"
	"warehouse-api/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// GetOutboundOrders returns list of outbound orders
func GetOutboundOrders(c *gin.Context) {
	var orders []models.OutboundOrder
	query := database.DB.Preload("Customer").Preload("Items.Product")

	// Filter by status
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Order("created_at DESC").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch outbound orders"})
		return
	}

	c.JSON(http.StatusOK, orders)
}

// GetOutboundOrder returns a single outbound order
func GetOutboundOrder(c *gin.Context) {
	id := c.Param("id")
	var order models.OutboundOrder

	if err := database.DB.Preload("Customer").
		Preload("Items.Product").
		First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Outbound order not found"})
		return
	}

	c.JSON(http.StatusOK, order)
}

// CreateOutboundOrder creates a new outbound order
func CreateOutboundOrder(c *gin.Context) {
	var order models.OutboundOrder
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	order.CreatedBy = userID.(uint)
	order.Status = "pending"
	order.OrderDate = time.Now()

	if err := database.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create outbound order"})
		return
	}

	// Load relations
	database.DB.Preload("Customer").Preload("Items.Product").First(&order, order.ID)

	c.JSON(http.StatusCreated, order)
}

// UpdateOutboundOrder updates an existing outbound order
func UpdateOutboundOrder(c *gin.Context) {
	id := c.Param("id")
	var order models.OutboundOrder

	if err := database.DB.First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Outbound order not found"})
		return
	}

	// Don't allow updates if already shipped
	if order.Status == "shipped" || order.Status == "delivered" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot update shipped or delivered order"})
		return
	}

	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update outbound order"})
		return
	}

	c.JSON(http.StatusOK, order)
}

// PickOutboundOrder processes picking of outbound order items
func PickOutboundOrder(c *gin.Context) {
	id := c.Param("id")
	
	var req struct {
		Items []struct {
			ItemID     uint `json:"item_id" binding:"required"`
			Quantity   int  `json:"quantity" binding:"required,gt=0"`
			LocationID uint `json:"location_id" binding:"required"`
		} `json:"items" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")

	err := database.DB.Transaction(func(tx *gorm.DB) error {
		// Get outbound order
		var order models.OutboundOrder
		if err := tx.Preload("Items").First(&order, id).Error; err != nil {
			return err
		}

		if order.Status == "shipped" || order.Status == "delivered" {
			return gorm.ErrInvalidData
		}

		// Process each item
		for _, item := range req.Items {
			var orderItem models.OutboundOrderItem
			if err := tx.First(&orderItem, item.ItemID).Error; err != nil {
				return err
			}

			// Check inventory availability
			var inventory models.Inventory
			if err := tx.Where("product_id = ? AND location_id = ?", orderItem.ProductID, item.LocationID).
				First(&inventory).Error; err != nil {
				return err
			}

			if inventory.Quantity < item.Quantity {
				return gorm.ErrInvalidData
			}

			// Update picked quantity
			orderItem.PickedQty += item.Quantity
			if err := tx.Save(&orderItem).Error; err != nil {
				return err
			}

			// Decrease inventory
			inventory.Quantity -= item.Quantity
			if err := tx.Save(&inventory).Error; err != nil {
				return err
			}

			// Record stock movement
			movement := models.StockMovement{
				ProductID:      orderItem.ProductID,
				FromLocationID: &item.LocationID,
				Quantity:       item.Quantity,
				MovementType:   "outbound",
				ReferenceType:  "outbound_order",
				ReferenceID:    &order.ID,
				PerformedBy:    userID.(uint),
				PerformedAt:    time.Now(),
			}
			if err := tx.Create(&movement).Error; err != nil {
				return err
			}
		}

		// Check if all items are fully picked
		var allPicked = true
		for _, item := range order.Items {
			var updated models.OutboundOrderItem
			tx.First(&updated, item.ID)
			if updated.PickedQty < updated.OrderedQty {
				allPicked = false
				break
			}
		}

		// Update order status
		if allPicked {
			order.Status = "packing"
			order.PickedBy = &[]uint{userID.(uint)}[0]
		} else {
			order.Status = "picking"
		}

		if err := tx.Save(&order).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to pick items"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Items picked successfully"})
}

// ShipOutboundOrder marks order as shipped
func ShipOutboundOrder(c *gin.Context) {
	id := c.Param("id")
	
	var req struct {
		TrackingNumber string `json:"tracking_number" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var order models.OutboundOrder
	if err := database.DB.First(&order, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Outbound order not found"})
		return
	}

	if order.Status != "packing" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Order must be in packing status"})
		return
	}

	now := time.Now()
	order.Status = "shipped"
	order.ShippedDate = &now
	order.TrackingNumber = req.TrackingNumber

	if err := database.DB.Save(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update order"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order shipped successfully"})
}

// GetCustomers returns list of customers
func GetCustomers(c *gin.Context) {
	var customers []models.Customer
	query := database.DB

	if active := c.Query("is_active"); active != "" {
		query = query.Where("is_active = ?", active)
	}

	if err := query.Find(&customers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch customers"})
		return
	}

	c.JSON(http.StatusOK, customers)
}

// CreateCustomer creates a new customer
func CreateCustomer(c *gin.Context) {
	var customer models.Customer
	if err := c.ShouldBindJSON(&customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&customer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create customer"})
		return
	}

	c.JSON(http.StatusCreated, customer)
}

// UpdateCustomer updates an existing customer
func UpdateCustomer(c *gin.Context) {
	id := c.Param("id")
	var customer models.Customer

	if err := database.DB.First(&customer, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Customer not found"})
		return
	}

	if err := c.ShouldBindJSON(&customer); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Save(&customer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update customer"})
		return
	}

	c.JSON(http.StatusOK, customer)
}
