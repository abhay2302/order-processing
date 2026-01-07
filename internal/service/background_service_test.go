package service

import (
	"fmt"
	"order-processing-system/internal/domain"
	"order-processing-system/internal/repository"
	"testing"
)

func createTestBackgroundService() (*BackgroundService, *OrderService, repository.OrderRepository) {
	repo := repository.NewInMemoryOrderRepository()
	orderService := NewOrderService(repo)
	backgroundService := NewBackgroundService(repo, orderService)
	return backgroundService, orderService, repo
}

func TestBackgroundService_ProcessPendingOrders(t *testing.T) {
	bgService, orderService, _ := createTestBackgroundService()

	// Create some PENDING orders
	req1 := createValidOrderRequest()
	req1.CustomerID = "customer-1"
	order1, _ := orderService.CreateOrder(req1)

	req2 := createValidOrderRequest()
	req2.CustomerID = "customer-2"
	order2, _ := orderService.CreateOrder(req2)

	// Create one PROCESSING order (should not be affected)
	req3 := createValidOrderRequest()
	req3.CustomerID = "customer-3"
	order3, _ := orderService.CreateOrder(req3)
	orderService.UpdateOrderStatus(order3.ID, domain.StatusProcessing)

	// Process pending orders
	result := bgService.ProcessPendingOrders()

	// Verify results
	if result.ProcessedCount != 2 {
		t.Errorf("ProcessPendingOrders() ProcessedCount = %v, want 2", result.ProcessedCount)
	}
	if result.ErrorCount != 0 {
		t.Errorf("ProcessPendingOrders() ErrorCount = %v, want 0", result.ErrorCount)
	}

	// Verify orders are now in PROCESSING status
	updatedOrder1, err := orderService.GetOrderByID(order1.ID)
	if err != nil {
		t.Fatalf("Failed to get updated order1: %v", err)
	}
	if updatedOrder1.Status != domain.StatusProcessing {
		t.Errorf("Order1 Status = %v, want %v", updatedOrder1.Status, domain.StatusProcessing)
	}

	updatedOrder2, err := orderService.GetOrderByID(order2.ID)
	if err != nil {
		t.Fatalf("Failed to get updated order2: %v", err)
	}
	if updatedOrder2.Status != domain.StatusProcessing {
		t.Errorf("Order2 Status = %v, want %v", updatedOrder2.Status, domain.StatusProcessing)
	}

	// Verify the already PROCESSING order is unchanged
	unchangedOrder3, err := orderService.GetOrderByID(order3.ID)
	if err != nil {
		t.Fatalf("Failed to get unchanged order3: %v", err)
	}
	if unchangedOrder3.Status != domain.StatusProcessing {
		t.Errorf("Order3 Status = %v, want %v", unchangedOrder3.Status, domain.StatusProcessing)
	}
}

func TestBackgroundService_ProcessPendingOrders_NoPendingOrders(t *testing.T) {
	bgService, orderService, _ := createTestBackgroundService()

	// Create only PROCESSING orders
	req1 := createValidOrderRequest()
	req1.CustomerID = "customer-1"
	order1, _ := orderService.CreateOrder(req1)
	orderService.UpdateOrderStatus(order1.ID, domain.StatusProcessing)

	// Process pending orders
	result := bgService.ProcessPendingOrders()

	// Verify results
	if result.ProcessedCount != 0 {
		t.Errorf("ProcessPendingOrders() ProcessedCount = %v, want 0", result.ProcessedCount)
	}
	if result.ErrorCount != 0 {
		t.Errorf("ProcessPendingOrders() ErrorCount = %v, want 0", result.ErrorCount)
	}
}

func TestBackgroundService_ProcessPendingOrders_EmptyRepository(t *testing.T) {
	bgService, _, _ := createTestBackgroundService()

	// Process pending orders with empty repository
	result := bgService.ProcessPendingOrders()

	// Verify results
	if result.ProcessedCount != 0 {
		t.Errorf("ProcessPendingOrders() ProcessedCount = %v, want 0", result.ProcessedCount)
	}
	if result.ErrorCount != 0 {
		t.Errorf("ProcessPendingOrders() ErrorCount = %v, want 0", result.ErrorCount)
	}
}

func TestBackgroundService_GetPendingOrderCount(t *testing.T) {
	bgService, orderService, _ := createTestBackgroundService()

	// Initially no orders
	count, err := bgService.GetPendingOrderCount()
	if err != nil {
		t.Errorf("GetPendingOrderCount() error = %v, want nil", err)
	}
	if count != 0 {
		t.Errorf("GetPendingOrderCount() = %v, want 0", count)
	}

	// Create some orders
	req1 := createValidOrderRequest()
	req1.CustomerID = "customer-1"
	orderService.CreateOrder(req1)

	req2 := createValidOrderRequest()
	req2.CustomerID = "customer-2"
	order2, _ := orderService.CreateOrder(req2)

	// Update one to PROCESSING
	orderService.UpdateOrderStatus(order2.ID, domain.StatusProcessing)

	// Check pending count
	count, err = bgService.GetPendingOrderCount()
	if err != nil {
		t.Errorf("GetPendingOrderCount() error = %v, want nil", err)
	}
	if count != 1 {
		t.Errorf("GetPendingOrderCount() = %v, want 1", count)
	}
}

func TestBackgroundService_GetProcessingOrderCount(t *testing.T) {
	bgService, orderService, _ := createTestBackgroundService()

	// Initially no orders
	count, err := bgService.GetProcessingOrderCount()
	if err != nil {
		t.Errorf("GetProcessingOrderCount() error = %v, want nil", err)
	}
	if count != 0 {
		t.Errorf("GetProcessingOrderCount() = %v, want 0", count)
	}

	// Create some orders
	req1 := createValidOrderRequest()
	req1.CustomerID = "customer-1"
	order1, _ := orderService.CreateOrder(req1)

	req2 := createValidOrderRequest()
	req2.CustomerID = "customer-2"
	order2, _ := orderService.CreateOrder(req2)

	// Update both to PROCESSING
	orderService.UpdateOrderStatus(order1.ID, domain.StatusProcessing)
	orderService.UpdateOrderStatus(order2.ID, domain.StatusProcessing)

	// Check processing count
	count, err = bgService.GetProcessingOrderCount()
	if err != nil {
		t.Errorf("GetProcessingOrderCount() error = %v, want nil", err)
	}
	if count != 2 {
		t.Errorf("GetProcessingOrderCount() = %v, want 2", count)
	}
}

func TestBackgroundService_ProcessPendingOrders_BatchProcessing(t *testing.T) {
	bgService, orderService, _ := createTestBackgroundService()

	// Create multiple PENDING orders
	orderCount := 5
	var orderIDs []string
	
	for i := 0; i < orderCount; i++ {
		req := createValidOrderRequest()
		req.CustomerID = fmt.Sprintf("customer-%d", i+1)
		order, _ := orderService.CreateOrder(req)
		orderIDs = append(orderIDs, order.ID)
	}

	// Verify all are PENDING
	pendingCount, _ := bgService.GetPendingOrderCount()
	if pendingCount != orderCount {
		t.Errorf("Initial pending count = %v, want %v", pendingCount, orderCount)
	}

	// Process all pending orders
	result := bgService.ProcessPendingOrders()

	// Verify all were processed
	if result.ProcessedCount != orderCount {
		t.Errorf("ProcessPendingOrders() ProcessedCount = %v, want %v", result.ProcessedCount, orderCount)
	}
	if result.ErrorCount != 0 {
		t.Errorf("ProcessPendingOrders() ErrorCount = %v, want 0", result.ErrorCount)
	}

	// Verify no pending orders remain
	pendingCount, _ = bgService.GetPendingOrderCount()
	if pendingCount != 0 {
		t.Errorf("Final pending count = %v, want 0", pendingCount)
	}

	// Verify all orders are now PROCESSING
	processingCount, _ := bgService.GetProcessingOrderCount()
	if processingCount != orderCount {
		t.Errorf("Final processing count = %v, want %v", processingCount, orderCount)
	}

	// Verify each individual order status
	for _, orderID := range orderIDs {
		order, err := orderService.GetOrderByID(orderID)
		if err != nil {
			t.Errorf("Failed to get order %s: %v", orderID, err)
			continue
		}
		if order.Status != domain.StatusProcessing {
			t.Errorf("Order %s Status = %v, want %v", orderID, order.Status, domain.StatusProcessing)
		}
	}
}