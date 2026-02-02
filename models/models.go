package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents system users
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Username  string         `gorm:"uniqueIndex;not null" json:"username"`
	Email     string         `gorm:"uniqueIndex;not null" json:"email"`
	Password  string         `gorm:"not null" json:"-"`
	FullName  string         `json:"full_name"`
	Role      string         `gorm:"type:varchar(20);default:'staff'" json:"role"` // admin, manager, staff
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Category represents product categories
type Category struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"not null" json:"name"`
	Description string         `json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
	Products    []Product      `gorm:"foreignKey:CategoryID" json:"products,omitempty"`
}

// Product represents warehouse products
type Product struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	SKU            string         `gorm:"uniqueIndex;not null" json:"sku"`
	Name           string         `gorm:"not null" json:"name"`
	Description    string         `json:"description"`
	CategoryID     uint           `json:"category_id"`
	Category       Category       `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	UnitPrice      float64        `json:"unit_price"`
	Weight         float64        `json:"weight"`         // in kg
	Width          float64        `json:"width"`          // in cm
	Height         float64        `json:"height"`         // in cm
	Length         float64        `json:"length"`         // in cm
	MinStockLevel  int            `json:"min_stock_level"`
	MaxStockLevel  int            `json:"max_stock_level"`
	ReorderPoint   int            `json:"reorder_point"`
	ImageURL       string         `json:"image_url"`
	Barcode        string         `gorm:"uniqueIndex" json:"barcode"`
	IsActive       bool           `gorm:"default:true" json:"is_active"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// Location represents storage locations in warehouse
type Location struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Code         string         `gorm:"uniqueIndex;not null" json:"code"` // e.g., A-01-02-03
	Zone         string         `json:"zone"`                              // A, B, C, etc.
	Aisle        string         `json:"aisle"`
	Rack         string         `json:"rack"`
	Shelf        string         `json:"shelf"`
	LocationType string         `json:"location_type"` // standard, cold, hazmat
	Capacity     int            `json:"capacity"`
	Status       string         `gorm:"default:'available'" json:"status"` // available, occupied, reserved, maintenance
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// Inventory represents stock levels
type Inventory struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	ProductID     uint           `json:"product_id"`
	Product       Product        `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	LocationID    uint           `json:"location_id"`
	Location      Location       `gorm:"foreignKey:LocationID" json:"location,omitempty"`
	Quantity      int            `gorm:"not null" json:"quantity"`
	BatchNumber   string         `json:"batch_number"`
	LotNumber     string         `json:"lot_number"`
	ManufactureDate *time.Time   `json:"manufacture_date"`
	ExpiryDate    *time.Time     `json:"expiry_date"`
	LastUpdated   time.Time      `gorm:"autoUpdateTime" json:"last_updated"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// Supplier represents product suppliers
type Supplier struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"not null" json:"name"`
	Code        string         `gorm:"uniqueIndex" json:"code"`
	ContactName string         `json:"contact_name"`
	Email       string         `json:"email"`
	Phone       string         `json:"phone"`
	Address     string         `json:"address"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// InboundOrder represents incoming stock orders
type InboundOrder struct {
	ID             uint              `gorm:"primaryKey" json:"id"`
	OrderNumber    string            `gorm:"uniqueIndex;not null" json:"order_number"`
	SupplierID     uint              `json:"supplier_id"`
	Supplier       Supplier          `gorm:"foreignKey:SupplierID" json:"supplier,omitempty"`
	ExpectedDate   *time.Time        `json:"expected_date"`
	ReceivedDate   *time.Time        `json:"received_date"`
	Status         string            `gorm:"default:'pending'" json:"status"` // pending, receiving, completed, cancelled
	Notes          string            `json:"notes"`
	CreatedBy      uint              `json:"created_by"`
	ReceivedBy     *uint             `json:"received_by"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	DeletedAt      gorm.DeletedAt    `gorm:"index" json:"-"`
	Items          []InboundOrderItem `gorm:"foreignKey:InboundOrderID" json:"items,omitempty"`
}

// InboundOrderItem represents items in an inbound order
type InboundOrderItem struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	InboundOrderID uint           `json:"inbound_order_id"`
	ProductID      uint           `json:"product_id"`
	Product        Product        `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	ExpectedQty    int            `json:"expected_qty"`
	ReceivedQty    int            `gorm:"default:0" json:"received_qty"`
	UnitPrice      float64        `json:"unit_price"`
	BatchNumber    string         `json:"batch_number"`
	ExpiryDate     *time.Time     `json:"expiry_date"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// Customer represents customers
type Customer struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"not null" json:"name"`
	Code        string         `gorm:"uniqueIndex" json:"code"`
	ContactName string         `json:"contact_name"`
	Email       string         `json:"email"`
	Phone       string         `json:"phone"`
	Address     string         `json:"address"`
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// OutboundOrder represents outgoing orders
type OutboundOrder struct {
	ID             uint               `gorm:"primaryKey" json:"id"`
	OrderNumber    string             `gorm:"uniqueIndex;not null" json:"order_number"`
	CustomerID     uint               `json:"customer_id"`
	Customer       Customer           `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	OrderDate      time.Time          `json:"order_date"`
	RequiredDate   *time.Time         `json:"required_date"`
	ShippedDate    *time.Time         `json:"shipped_date"`
	Status         string             `gorm:"default:'pending'" json:"status"` // pending, picking, packing, shipped, delivered, cancelled
	ShippingAddress string            `json:"shipping_address"`
	TrackingNumber string             `json:"tracking_number"`
	Notes          string             `json:"notes"`
	CreatedBy      uint               `json:"created_by"`
	PickedBy       *uint              `json:"picked_by"`
	PackedBy       *uint              `json:"packed_by"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
	DeletedAt      gorm.DeletedAt     `gorm:"index" json:"-"`
	Items          []OutboundOrderItem `gorm:"foreignKey:OutboundOrderID" json:"items,omitempty"`
}

// OutboundOrderItem represents items in an outbound order
type OutboundOrderItem struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	OutboundOrderID uint           `json:"outbound_order_id"`
	ProductID       uint           `json:"product_id"`
	Product         Product        `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	OrderedQty      int            `json:"ordered_qty"`
	PickedQty       int            `gorm:"default:0" json:"picked_qty"`
	UnitPrice       float64        `json:"unit_price"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// StockMovement represents all stock movements
type StockMovement struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	ProductID      uint           `json:"product_id"`
	Product        Product        `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	FromLocationID *uint          `json:"from_location_id"`
	FromLocation   *Location      `gorm:"foreignKey:FromLocationID" json:"from_location,omitempty"`
	ToLocationID   *uint          `json:"to_location_id"`
	ToLocation     *Location      `gorm:"foreignKey:ToLocationID" json:"to_location,omitempty"`
	Quantity       int            `json:"quantity"`
	MovementType   string         `json:"movement_type"` // inbound, outbound, transfer, adjustment
	ReferenceType  string         `json:"reference_type"` // inbound_order, outbound_order, adjustment, transfer
	ReferenceID    *uint          `json:"reference_id"`
	Notes          string         `json:"notes"`
	PerformedBy    uint           `json:"performed_by"`
	PerformedAt    time.Time      `json:"performed_at"`
	CreatedAt      time.Time      `json:"created_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}
