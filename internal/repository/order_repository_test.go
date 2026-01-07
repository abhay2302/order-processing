package repository

import (
	"order-processing-system/internal/domain"
	"testing"
)

func createTestOrder(customerID string) *domain.Order {
	item, _ := domain.NewOrderItem("product-1", 2, 10.50)
	order, _ := domain.NewOrder(customerID, []domain.OrderItem{*item})
	return order
}

func TestInMemoryOrderRepository_Save(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	order := createTestOrder("customer-1")

	err := repo.Save(order)
	if err != nil {
		t.Errorf("Save() error = %v, want nil", err)
	}

	if repo.Count() != 1 {
		t.Errorf("Count() = %v, want 1", repo.Count())
	}
}

func TestInMemoryOrderRepository_Save_NilOrder(t *testing.T) {
	repo := NewInMemoryOrderRepository()

	err := repo.Save(nil)
	if err == nil {
		t.Errorf("Save(nil) error = nil, want error")
	}
}

func TestInMemoryOrderRepository_FindByID(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	order := createTestOrder("customer-1")
	
	// Save the order first
	repo.Save(order)

	// Test finding existing order
	found, err := repo.FindByID(order.ID)
	if err != nil {
		t.Errorf("FindByID() error = %v, want nil", err)
	}
	if found.ID != order.ID {
		t.Errorf("FindByID() ID = %v, want %v", found.ID, order.ID)
	}
	if found.CustomerID != order.CustomerID {
		t.Errorf("FindByID() CustomerID = %v, want %v", found.CustomerID, order.CustomerID)
	}

	// Test finding non-existent order
	_, err = repo.FindByID("non-existent")
	if err == nil {
		t.Errorf("FindByID(non-existent) error = nil, want error")
	}

	// Test empty ID
	_, err = repo.FindByID("")
	if err == nil {
		t.Errorf("FindByID('') error = nil, want error")
	}
}

func TestInMemoryOrderRepository_FindAll(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	
	// Create orders with different statuses
	order1 := createTestOrder("customer-1")
	order2 := createTestOrder("customer-2")
	order2.UpdateStatus(domain.StatusProcessing)
	
	repo.Save(order1)
	repo.Save(order2)

	// Test finding all orders
	all, err := repo.FindAll(nil)
	if err != nil {
		t.Errorf("FindAll(nil) error = %v, want nil", err)
	}
	if len(all) != 2 {
		t.Errorf("FindAll(nil) count = %v, want 2", len(all))
	}

	// Test filtering by PENDING status
	pendingFilter := domain.StatusPending
	pending, err := repo.FindAll(&pendingFilter)
	if err != nil {
		t.Errorf("FindAll(PENDING) error = %v, want nil", err)
	}
	if len(pending) != 1 {
		t.Errorf("FindAll(PENDING) count = %v, want 1", len(pending))
	}
	if pending[0].Status != domain.StatusPending {
		t.Errorf("FindAll(PENDING) status = %v, want %v", pending[0].Status, domain.StatusPending)
	}

	// Test filtering by PROCESSING status
	processingFilter := domain.StatusProcessing
	processing, err := repo.FindAll(&processingFilter)
	if err != nil {
		t.Errorf("FindAll(PROCESSING) error = %v, want nil", err)
	}
	if len(processing) != 1 {
		t.Errorf("FindAll(PROCESSING) count = %v, want 1", len(processing))
	}
	if processing[0].Status != domain.StatusProcessing {
		t.Errorf("FindAll(PROCESSING) status = %v, want %v", processing[0].Status, domain.StatusProcessing)
	}
}

func TestInMemoryOrderRepository_FindByStatus(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	
	// Create orders with different statuses
	order1 := createTestOrder("customer-1")
	order2 := createTestOrder("customer-2")
	order3 := createTestOrder("customer-3")
	
	order2.UpdateStatus(domain.StatusProcessing)
	order3.UpdateStatus(domain.StatusProcessing)
	
	repo.Save(order1)
	repo.Save(order2)
	repo.Save(order3)

	// Test finding by PENDING status
	pending, err := repo.FindByStatus(domain.StatusPending)
	if err != nil {
		t.Errorf("FindByStatus(PENDING) error = %v, want nil", err)
	}
	if len(pending) != 1 {
		t.Errorf("FindByStatus(PENDING) count = %v, want 1", len(pending))
	}

	// Test finding by PROCESSING status
	processing, err := repo.FindByStatus(domain.StatusProcessing)
	if err != nil {
		t.Errorf("FindByStatus(PROCESSING) error = %v, want nil", err)
	}
	if len(processing) != 2 {
		t.Errorf("FindByStatus(PROCESSING) count = %v, want 2", len(processing))
	}

	// Test finding by non-existent status
	shipped, err := repo.FindByStatus(domain.StatusShipped)
	if err != nil {
		t.Errorf("FindByStatus(SHIPPED) error = %v, want nil", err)
	}
	if len(shipped) != 0 {
		t.Errorf("FindByStatus(SHIPPED) count = %v, want 0", len(shipped))
	}
}

func TestInMemoryOrderRepository_DataIntegrity(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	order := createTestOrder("customer-1")
	
	// Save the order
	repo.Save(order)
	
	// Modify the original order
	originalStatus := order.Status
	order.UpdateStatus(domain.StatusProcessing)
	
	// Retrieve the order from repository
	retrieved, err := repo.FindByID(order.ID)
	if err != nil {
		t.Errorf("FindByID() error = %v, want nil", err)
	}
	
	// The retrieved order should have the original status (data integrity)
	if retrieved.Status != originalStatus {
		t.Errorf("Data integrity failed: retrieved status = %v, want %v", retrieved.Status, originalStatus)
	}
	
	// Modify the retrieved order
	retrieved.UpdateStatus(domain.StatusShipped)
	
	// Retrieve again to ensure the modification didn't affect the stored copy
	retrieved2, err := repo.FindByID(order.ID)
	if err != nil {
		t.Errorf("FindByID() error = %v, want nil", err)
	}
	
	if retrieved2.Status != originalStatus {
		t.Errorf("Data integrity failed: retrieved2 status = %v, want %v", retrieved2.Status, originalStatus)
	}
}

func TestInMemoryOrderRepository_Clear(t *testing.T) {
	repo := NewInMemoryOrderRepository()
	
	// Add some orders
	order1 := createTestOrder("customer-1")
	order2 := createTestOrder("customer-2")
	repo.Save(order1)
	repo.Save(order2)
	
	if repo.Count() != 2 {
		t.Errorf("Count() = %v, want 2", repo.Count())
	}
	
	// Clear the repository
	repo.Clear()
	
	if repo.Count() != 0 {
		t.Errorf("Count() after Clear() = %v, want 0", repo.Count())
	}
	
	// Verify orders are actually gone
	_, err := repo.FindByID(order1.ID)
	if err == nil {
		t.Errorf("FindByID() after Clear() should return error")
	}
}