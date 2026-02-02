package controllers

import (
	"net/http"
	"warehouse-api/database"
	"warehouse-api/models"

	"github.com/gin-gonic/gin"
)

// GetLocations returns list of warehouse locations
func GetLocations(c *gin.Context) {
	var locations []models.Location
	query := database.DB

	// Filter by zone
	if zone := c.Query("zone"); zone != "" {
		query = query.Where("zone = ?", zone)
	}

	// Filter by status
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}

	// Filter by location type
	if locationType := c.Query("location_type"); locationType != "" {
		query = query.Where("location_type = ?", locationType)
	}

	if err := query.Order("code").Find(&locations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch locations"})
		return
	}

	c.JSON(http.StatusOK, locations)
}

// GetLocation returns a single location by ID
func GetLocation(c *gin.Context) {
	id := c.Param("id")
	var location models.Location

	if err := database.DB.First(&location, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Location not found"})
		return
	}

	// Get inventory at this location
	var inventories []models.Inventory
	database.DB.Preload("Product").Where("location_id = ?", id).Find(&inventories)

	c.JSON(http.StatusOK, gin.H{
		"location":   location,
		"inventories": inventories,
	})
}

// CreateLocation creates a new warehouse location
func CreateLocation(c *gin.Context) {
	var location models.Location
	if err := c.ShouldBindJSON(&location); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Create(&location).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create location"})
		return
	}

	c.JSON(http.StatusCreated, location)
}

// UpdateLocation updates an existing location
func UpdateLocation(c *gin.Context) {
	id := c.Param("id")
	var location models.Location

	if err := database.DB.First(&location, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Location not found"})
		return
	}

	if err := c.ShouldBindJSON(&location); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := database.DB.Save(&location).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update location"})
		return
	}

	c.JSON(http.StatusOK, location)
}

// DeleteLocation soft deletes a location
func DeleteLocation(c *gin.Context) {
	id := c.Param("id")
	
	// Check if location has inventory
	var count int64
	database.DB.Model(&models.Inventory{}).Where("location_id = ? AND quantity > 0", id).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot delete location with existing inventory"})
		return
	}

	if err := database.DB.Delete(&models.Location{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete location"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Location deleted successfully"})
}
