package service

import (
	"order-processing-system/internal/domain"
	"order-processing-system/internal/repository"
	"testing"
)

func createTestService() *OrderService {
	repo := repository.NewInMemoryOrderRepository()
	return NewOrderService(repo)
}

func createValidOrderRequest() CreateOrderRequest {
	return CreateOrderRequest{
		CustomerID: "customer-1",
		Items: []CreateOrderItemRequest{
			{
				ProductID: "product-1",
				Quantity:  2,
				UnitPrice: 10.50,
			},
			{
				ProductID: "product-2",
				Quantity:  1,
				UnitPrice: 5.25,
			},
		},
	}
}

func TestOrderService_CreateOrder(t *testing.T) {
	service := createTestService()
	req := createValidOrderRequest()

	response, err := service.CreateOrder(req)
	if err != nil {
		t.Errorf("CreateOrder() error = %v, want nil", err)
		return
	}

	if response.CustomerID != req.CustomerID {
		t.Errorf("CreateOrder() CustomerID = %v, want %v", response.CustomerID, req.CustomerID)
	}
	if response.Status != domain.StatusPending {
		t.Errorf("CreateOrder() Status = %v, want %v", response.Status, domain.StatusPending)
	}
	if len(response.Items) != len(req.Items) {
		t.Errorf("CreateOrder() Items count = %v, want %v", len(response.Items), len(req.Items))
	}
	if response.ID == "" {
		t.Errorf("CreateOrder() ID should not be empty")
	}
	
	expectedTotal := (2 * 10.50) + (1 * 5.25)
	if response.TotalAmount != expectedTotal {
		t.Errorf("CreateOrder() TotalAmount = %v, want %v", response.TotalAmount, expectedTotal)
	}
}

func TestOrderService_CreateOrder_InvalidData(t *testing.T) {
	service := createTestService()

	tests := []struct {
		name string
		req  CreateOrderRequest
	}{
		{
			name: "empty customer ID",
			req: CreateOrderRequest{
				CustomerID: "",
				Items: []CreateOrderItemRequest{
					{ProductID: "product-1", Quantity: 1, UnitPrice: 10.00},
				},
			},
		},
		{
			name: "empty items",
			req: CreateOrderRequest{
				CustomerID: "customer-1",
				Items:      []CreateOrderItemRequest{},
			},
		},
		{
			name: "empty product ID",
			req: CreateOrderRequest{
				CustomerID: "customer-1",
				Items: []CreateOrderItemRequest{
					{ProductID: "", Quantity: 1, UnitPrice: 10.00},
				},
			},
		},
		{
			name: "zero quantity",
			req: CreateOrderRequest{
				CustomerID: "customer-1",
				Items: []CreateOrderItemRequest{
					{ProductID: "product-1", Quantity: 0, UnitPrice: 10.00},
				},
			},
		},
		{
			name: "negative unit price",
			req: CreateOrderRequest{
				CustomerID: "customer-1",
				Items: []CreateOrderItemRequest{
					{ProductID: "product-1", Quantity: 1, UnitPrice: -10.00},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.CreateOrder(tt.req)
			if err == nil {
				t.Errorf("CreateOrder() error = nil, want error for %s", tt.name)
			}
		})
	}
}

func TestOrderService_GetOrderByID(t *testing.T) {
	service := createTestService()
	req := createValidOrderRequest()

	// Create an order first
	created, err := service.CreateOrder(req)
	if err != nil {
		t.Fatalf("Failed to create order: %v", err)
	}

	// Test retrieving the order
	retrieved, err := service.GetOrderByID(created.ID)
	if err != nil {
		t.Errorf("GetOrderByID() error = %v, want nil", err)
		return
	}

	if retrieved.ID != created.ID {
		t.Errorf("GetOrderByID() ID = %v, want %v", retrieved.ID, created.ID)
	}
	if retrieved.CustomerID != created.CustomerID {
		t.Errorf("GetOrderByID() CustomerID = %v, want %v", retrieved.CustomerID, created.CustomerID)
	}

	// Test retrieving non-existent order
	_, err = service.GetOrderByID("non-existent")
	if err == nil {
		t.Errorf("GetOrderByID(non-existent) error = nil, want error")
	}

	// Test empty ID
	_, err = service.GetOrderByID("")
	if err == nil {
		t.Errorf("GetOrderByID('') error = nil, want error")
	}
}

func TestOrderService_ListOrders(t *testing.T) {
	service := createTestService()

	// Create orders with different statuses
	req1 := createValidOrderRequest()
	req1.CustomerID = "customer-1"
	_, _ = service.CreateOrder(req1)

	req2 := createValidOrderRequest()
	req2.CustomerID = "customer-2"
	order2, _ := service.CreateOrder(req2)

	// Update one order to PROCESSING status
	service.UpdateOrderStatus(order2.ID, domain.StatusProcessing)

	// Test listing all orders
	allOrders, err := service.ListOrders(nil)
	if err != nil {
		t.Errorf("ListOrders(nil) error = %v, want nil", err)
	}
	if len(allOrders) != 2 {
		t.Errorf("ListOrders(nil) count = %v, want 2", len(allOrders))
	}

	// Test filtering by PENDING status
	pendingFilter := domain.StatusPending
	pendingOrders, err := service.ListOrders(&pendingFilter)
	if err != nil {
		t.Errorf("ListOrders(PENDING) error = %v, want nil", err)
	}
	if len(pendingOrders) != 1 {
		t.Errorf("ListOrders(PENDING) count = %v, want 1", len(pendingOrders))
	}
	if pendingOrders[0].Status != domain.StatusPending {
		t.Errorf("ListOrders(PENDING) status = %v, want %v", pendingOrders[0].Status, domain.StatusPending)
	}

	// Test filtering by PROCESSING status
	processingFilter := domain.StatusProcessing
	processingOrders, err := service.ListOrders(&processingFilter)
	if err != nil {
		t.Errorf("ListOrders(PROCESSING) error = %v, want nil", err)
	}
	if len(processingOrders) != 1 {
		t.Errorf("ListOrders(PROCESSING) count = %v, want 1", len(processingOrders))
	}
	if processingOrders[0].Status != domain.StatusProcessing {
		t.Errorf("ListOrders(PROCESSING) status = %v, want %v", processingOrders[0].Status, domain.StatusProcessing)
	}
}

func TestOrderService_UpdateOrderStatus(t *testing.T) {
	service := createTestService()
	req := createValidOrderRequest()

	// Create an order
	order, err := service.CreateOrder(req)
	if err != nil {
		t.Fatalf("Failed to create order: %v", err)
	}

	// Test valid status transition
	updated, err := service.UpdateOrderStatus(order.ID, domain.StatusProcessing)
	if err != nil {
		t.Errorf("UpdateOrderStatus() error = %v, want nil", err)
		return
	}
	if updated.Status != domain.StatusProcessing {
		t.Errorf("UpdateOrderStatus() Status = %v, want %v", updated.Status, domain.StatusProcessing)
	}

	// Test invalid status transition
	_, err = service.UpdateOrderStatus(order.ID, domain.StatusPending)
	if err == nil {
		t.Errorf("UpdateOrderStatus() error = nil, want error for invalid transition")
	}

	// Test non-existent order
	_, err = service.UpdateOrderStatus("non-existent", domain.StatusProcessing)
	if err == nil {
		t.Errorf("UpdateOrderStatus(non-existent) error = nil, want error")
	}

	// Test empty order ID
	_, err = service.UpdateOrderStatus("", domain.StatusProcessing)
	if err == nil {
		t.Errorf("UpdateOrderStatus('') error = nil, want error")
	}
}

func TestOrderService_ResponseFormat(t *testing.T) {
	service := createTestService()
	req := createValidOrderRequest()

	response, err := service.CreateOrder(req)
	if err != nil {
		t.Fatalf("Failed to create order: %v", err)
	}

	// Test OrderResponse format
	if response.CreatedAt == "" {
		t.Errorf("OrderResponse.CreatedAt should not be empty")
	}
	if response.UpdatedAt == "" {
		t.Errorf("OrderResponse.UpdatedAt should not be empty")
	}
	if len(response.Items) != 2 {
		t.Errorf("OrderResponse.Items count = %v, want 2", len(response.Items))
	}

	// Test item response format
	item := response.Items[0]
	if item.ProductID == "" {
		t.Errorf("OrderItemResponse.ProductID should not be empty")
	}
	if item.TotalPrice != float64(item.Quantity)*item.UnitPrice {
		t.Errorf("OrderItemResponse.TotalPrice = %v, want %v", 
			item.TotalPrice, float64(item.Quantity)*item.UnitPrice)
	}

	// Test list response format
	listOrders, err := service.ListOrders(nil)
	if err != nil {
		t.Fatalf("Failed to list orders: %v", err)
	}
	
	listOrder := listOrders[0]
	if listOrder.ItemCount != 2 {
		t.Errorf("OrderListResponse.ItemCount = %v, want 2", listOrder.ItemCount)
	}
	if listOrder.CreatedAt == "" {
		t.Errorf("OrderListResponse.CreatedAt should not be empty")
	}
}

func TestOrderService_CancelOrder(t *testing.T) {
	service := createTestService()
	req := createValidOrderRequest()

	// Create an order
	order, err := service.CreateOrder(req)
	if err != nil {
		t.Fatalf("Failed to create order: %v", err)
	}

	// Test cancelling PENDING order
	cancelled, err := service.CancelOrder(order.ID)
	if err != nil {
		t.Errorf("CancelOrder() error = %v, want nil", err)
		return
	}
	if cancelled.Status != domain.StatusCancelled {
		t.Errorf("CancelOrder() Status = %v, want %v", cancelled.Status, domain.StatusCancelled)
	}

	// Test cancelling already cancelled order
	_, err = service.CancelOrder(order.ID)
	if err == nil {
		t.Errorf("CancelOrder() on cancelled order should return error")
	}

	// Test cancelling non-existent order
	_, err = service.CancelOrder("non-existent")
	if err == nil {
		t.Errorf("CancelOrder(non-existent) error = nil, want error")
	}

	// Test empty order ID
	_, err = service.CancelOrder("")
	if err == nil {
		t.Errorf("CancelOrder('') error = nil, want error")
	}
}

func TestOrderService_CancelOrder_NonPendingStatus(t *testing.T) {
	service := createTestService()
	req := createValidOrderRequest()

	// Create an order and update it to PROCESSING
	order, err := service.CreateOrder(req)
	if err != nil {
		t.Fatalf("Failed to create order: %v", err)
	}

	// Update to PROCESSING status
	_, err = service.UpdateOrderStatus(order.ID, domain.StatusProcessing)
	if err != nil {
		t.Fatalf("Failed to update order status: %v", err)
	}

	// Try to cancel PROCESSING order
	_, err = service.CancelOrder(order.ID)
	if err == nil {
		t.Errorf("CancelOrder() on PROCESSING order should return error")
	}
}