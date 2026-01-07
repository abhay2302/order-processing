package domain

import (
	"crypto/rand"
	"errors"
	"fmt"
	"time"
)

// OrderStatus represents the current state of an order
type OrderStatus string

const (
	StatusPending    OrderStatus = "PENDING"
	StatusProcessing OrderStatus = "PROCESSING"
	StatusShipped    OrderStatus = "SHIPPED"
	StatusDelivered  OrderStatus = "DELIVERED"
	StatusCancelled  OrderStatus = "CANCELLED"
)

// OrderItem represents an individual product within an order
type OrderItem struct {
	ProductID  string  `json:"product_id"`
	Quantity   int     `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
	TotalPrice float64 `json:"total_price"`
}

// NewOrderItem creates a new order item with calculated total price
func NewOrderItem(productID string, quantity int, unitPrice float64) (*OrderItem, error) {
	if productID == "" {
		return nil, errors.New("product ID cannot be empty")
	}
	if quantity <= 0 {
		return nil, errors.New("quantity must be positive")
	}
	if unitPrice <= 0 {
		return nil, errors.New("unit price must be positive")
	}

	return &OrderItem{
		ProductID:  productID,
		Quantity:   quantity,
		UnitPrice:  unitPrice,
		TotalPrice: float64(quantity) * unitPrice,
	}, nil
}

// CalculateItemTotal calculates the total price for this item
func (oi *OrderItem) CalculateItemTotal() float64 {
	return float64(oi.Quantity) * oi.UnitPrice
}

// generateUUID generates a simple UUID-like string
func generateUUID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// Order represents a customer order with multiple items
type Order struct {
	ID          string      `json:"id"`
	CustomerID  string      `json:"customer_id"`
	Items       []OrderItem `json:"items"`
	Status      OrderStatus `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	TotalAmount float64     `json:"total_amount"`
}

// NewOrder creates a new order with PENDING status
func NewOrder(customerID string, items []OrderItem) (*Order, error) {
	if customerID == "" {
		return nil, errors.New("customer ID cannot be empty")
	}
	if len(items) == 0 {
		return nil, errors.New("order must contain at least one item")
	}

	// Validate all items
	for i, item := range items {
		if item.ProductID == "" {
			return nil, errors.New("product ID cannot be empty")
		}
		if item.Quantity <= 0 {
			return nil, errors.New("quantity must be positive")
		}
		if item.UnitPrice <= 0 {
			return nil, errors.New("unit price must be positive")
		}
		// Recalculate total price to ensure consistency
		items[i].TotalPrice = item.CalculateItemTotal()
	}

	now := time.Now()
	order := &Order{
		ID:         generateUUID(),
		CustomerID: customerID,
		Items:      items,
		Status:     StatusPending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	order.TotalAmount = order.CalculateTotal()
	return order, nil
}

// CalculateTotal calculates the total amount for all items in the order
func (o *Order) CalculateTotal() float64 {
	total := 0.0
	for _, item := range o.Items {
		total += item.TotalPrice
	}
	return total
}

// AddItem adds a new item to the order
func (o *Order) AddItem(item OrderItem) error {
	if item.ProductID == "" {
		return errors.New("product ID cannot be empty")
	}
	if item.Quantity <= 0 {
		return errors.New("quantity must be positive")
	}
	if item.UnitPrice <= 0 {
		return errors.New("unit price must be positive")
	}

	// Ensure total price is calculated correctly
	item.TotalPrice = item.CalculateItemTotal()
	o.Items = append(o.Items, item)
	o.TotalAmount = o.CalculateTotal()
	o.UpdatedAt = time.Now()
	return nil
}

// CanTransitionTo checks if the order can transition to the given status
func (o *Order) CanTransitionTo(newStatus OrderStatus) bool {
	return GetStateMachine().CanTransition(o.Status, newStatus)
}

// UpdateStatus updates the order status if the transition is valid
func (o *Order) UpdateStatus(newStatus OrderStatus) error {
	if !o.CanTransitionTo(newStatus) {
		return errors.New("invalid status transition")
	}
	o.Status = newStatus
	o.UpdatedAt = time.Now()
	return nil
}