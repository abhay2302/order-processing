package domain

import (
	"testing"
)

func TestNewOrderItem(t *testing.T) {
	tests := []struct {
		name      string
		productID string
		quantity  int
		unitPrice float64
		wantErr   bool
	}{
		{
			name:      "valid order item",
			productID: "product-1",
			quantity:  2,
			unitPrice: 10.50,
			wantErr:   false,
		},
		{
			name:      "empty product ID",
			productID: "",
			quantity:  1,
			unitPrice: 10.00,
			wantErr:   true,
		},
		{
			name:      "zero quantity",
			productID: "product-1",
			quantity:  0,
			unitPrice: 10.00,
			wantErr:   true,
		},
		{
			name:      "negative quantity",
			productID: "product-1",
			quantity:  -1,
			unitPrice: 10.00,
			wantErr:   true,
		},
		{
			name:      "zero unit price",
			productID: "product-1",
			quantity:  1,
			unitPrice: 0,
			wantErr:   true,
		},
		{
			name:      "negative unit price",
			productID: "product-1",
			quantity:  1,
			unitPrice: -10.00,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item, err := NewOrderItem(tt.productID, tt.quantity, tt.unitPrice)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewOrderItem() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if item.ProductID != tt.productID {
					t.Errorf("NewOrderItem() ProductID = %v, want %v", item.ProductID, tt.productID)
				}
				if item.Quantity != tt.quantity {
					t.Errorf("NewOrderItem() Quantity = %v, want %v", item.Quantity, tt.quantity)
				}
				if item.UnitPrice != tt.unitPrice {
					t.Errorf("NewOrderItem() UnitPrice = %v, want %v", item.UnitPrice, tt.unitPrice)
				}
				expectedTotal := float64(tt.quantity) * tt.unitPrice
				if item.TotalPrice != expectedTotal {
					t.Errorf("NewOrderItem() TotalPrice = %v, want %v", item.TotalPrice, expectedTotal)
				}
			}
		})
	}
}

func TestNewOrder(t *testing.T) {
	validItem, _ := NewOrderItem("product-1", 2, 10.50)
	validItems := []OrderItem{*validItem}

	tests := []struct {
		name       string
		customerID string
		items      []OrderItem
		wantErr    bool
	}{
		{
			name:       "valid order",
			customerID: "customer-1",
			items:      validItems,
			wantErr:    false,
		},
		{
			name:       "empty customer ID",
			customerID: "",
			items:      validItems,
			wantErr:    true,
		},
		{
			name:       "empty items",
			customerID: "customer-1",
			items:      []OrderItem{},
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order, err := NewOrder(tt.customerID, tt.items)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewOrder() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if order.CustomerID != tt.customerID {
					t.Errorf("NewOrder() CustomerID = %v, want %v", order.CustomerID, tt.customerID)
				}
				if order.Status != StatusPending {
					t.Errorf("NewOrder() Status = %v, want %v", order.Status, StatusPending)
				}
				if len(order.Items) != len(tt.items) {
					t.Errorf("NewOrder() Items length = %v, want %v", len(order.Items), len(tt.items))
				}
				if order.ID == "" {
					t.Errorf("NewOrder() ID should not be empty")
				}
				if order.TotalAmount <= 0 {
					t.Errorf("NewOrder() TotalAmount = %v, should be positive", order.TotalAmount)
				}
			}
		})
	}
}

func TestOrder_CalculateTotal(t *testing.T) {
	item1, _ := NewOrderItem("product-1", 2, 10.50)
	item2, _ := NewOrderItem("product-2", 1, 5.25)
	items := []OrderItem{*item1, *item2}

	order, err := NewOrder("customer-1", items)
	if err != nil {
		t.Fatalf("Failed to create order: %v", err)
	}

	expectedTotal := (2 * 10.50) + (1 * 5.25)
	if order.TotalAmount != expectedTotal {
		t.Errorf("Order.CalculateTotal() = %v, want %v", order.TotalAmount, expectedTotal)
	}
}

func TestOrder_UpdateStatus(t *testing.T) {
	item, _ := NewOrderItem("product-1", 1, 10.00)
	order, _ := NewOrder("customer-1", []OrderItem{*item})

	// Test valid transition
	err := order.UpdateStatus(StatusProcessing)
	if err != nil {
		t.Errorf("Order.UpdateStatus() error = %v, want nil", err)
	}
	if order.Status != StatusProcessing {
		t.Errorf("Order.Status = %v, want %v", order.Status, StatusProcessing)
	}

	// Test invalid transition
	err = order.UpdateStatus(StatusPending)
	if err == nil {
		t.Errorf("Order.UpdateStatus() error = nil, want error for invalid transition")
	}
}