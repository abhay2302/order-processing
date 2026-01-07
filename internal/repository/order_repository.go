package repository

import (
	"errors"
	"order-processing-system/internal/domain"
	"sync"
)

// OrderRepository defines the interface for order data access
type OrderRepository interface {
	Save(order *domain.Order) error
	FindByID(id string) (*domain.Order, error)
	FindAll(statusFilter *domain.OrderStatus) ([]*domain.Order, error)
	FindByStatus(status domain.OrderStatus) ([]*domain.Order, error)
}

// InMemoryOrderRepository implements OrderRepository using in-memory storage
type InMemoryOrderRepository struct {
	orders map[string]*domain.Order
	mutex  sync.RWMutex
}

// NewInMemoryOrderRepository creates a new in-memory order repository
func NewInMemoryOrderRepository() *InMemoryOrderRepository {
	return &InMemoryOrderRepository{
		orders: make(map[string]*domain.Order),
	}
}

// Save persists an order to the repository
func (r *InMemoryOrderRepository) Save(order *domain.Order) error {
	if order == nil {
		return errors.New("order cannot be nil")
	}
	if order.ID == "" {
		return errors.New("order ID cannot be empty")
	}

	r.mutex.Lock()
	defer r.mutex.Unlock()

	// Create a copy to avoid external modifications
	orderCopy := *order
	r.orders[order.ID] = &orderCopy
	return nil
}

// FindByID retrieves an order by its ID
func (r *InMemoryOrderRepository) FindByID(id string) (*domain.Order, error) {
	if id == "" {
		return nil, errors.New("order ID cannot be empty")
	}

	r.mutex.RLock()
	defer r.mutex.RUnlock()

	order, exists := r.orders[id]
	if !exists {
		return nil, errors.New("order not found")
	}

	// Return a copy to prevent external modifications
	orderCopy := *order
	return &orderCopy, nil
}

// FindAll retrieves all orders, optionally filtered by status
func (r *InMemoryOrderRepository) FindAll(statusFilter *domain.OrderStatus) ([]*domain.Order, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var result []*domain.Order
	for _, order := range r.orders {
		// Apply status filter if provided
		if statusFilter != nil && order.Status != *statusFilter {
			continue
		}
		
		// Create a copy to prevent external modifications
		orderCopy := *order
		result = append(result, &orderCopy)
	}

	return result, nil
}

// FindByStatus retrieves all orders with a specific status
func (r *InMemoryOrderRepository) FindByStatus(status domain.OrderStatus) ([]*domain.Order, error) {
	return r.FindAll(&status)
}

// Count returns the total number of orders in the repository
func (r *InMemoryOrderRepository) Count() int {
	r.mutex.RLock()
	defer r.mutex.RUnlock()
	return len(r.orders)
}

// Clear removes all orders from the repository (useful for testing)
func (r *InMemoryOrderRepository) Clear() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.orders = make(map[string]*domain.Order)
}