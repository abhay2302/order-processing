package service

import (
	"errors"
	"fmt"
	"order-processing-system/internal/domain"
	"order-processing-system/internal/repository"
)

// OrderService provides business logic for order operations
type OrderService struct {
	repo repository.OrderRepository
}

// NewOrderService creates a new order service
func NewOrderService(repo repository.OrderRepository) *OrderService {
	return &OrderService{
		repo: repo,
	}
}

// CreateOrderRequest represents the data needed to create an order
type CreateOrderRequest struct {
	CustomerID string                    `json:"customer_id"`
	Items      []CreateOrderItemRequest `json:"items"`
}

// CreateOrderItemRequest represents an item in the create order request
type CreateOrderItemRequest struct {
	ProductID string  `json:"product_id"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
}

// OrderResponse represents the response format for order operations
type OrderResponse struct {
	ID          string                `json:"id"`
	CustomerID  string                `json:"customer_id"`
	Items       []OrderItemResponse   `json:"items"`
	Status      domain.OrderStatus    `json:"status"`
	CreatedAt   string                `json:"created_at"`
	UpdatedAt   string                `json:"updated_at"`
	TotalAmount float64               `json:"total_amount"`
}

// OrderItemResponse represents an order item in the response
type OrderItemResponse struct {
	ProductID  string  `json:"product_id"`
	Quantity   int     `json:"quantity"`
	UnitPrice  float64 `json:"unit_price"`
	TotalPrice float64 `json:"total_price"`
}

// OrderListResponse represents a simplified order for listing operations
type OrderListResponse struct {
	ID          string             `json:"id"`
	CustomerID  string             `json:"customer_id"`
	Status      domain.OrderStatus `json:"status"`
	CreatedAt   string             `json:"created_at"`
	TotalAmount float64            `json:"total_amount"`
	ItemCount   int                `json:"item_count"`
}

// CreateOrder creates a new order with validation
func (s *OrderService) CreateOrder(req CreateOrderRequest) (*OrderResponse, error) {
	// Validate request
	if err := s.validateCreateOrderRequest(req); err != nil {
		return nil, fmt.Errorf("invalid order data: %w", err)
	}

	// Convert request items to domain items
	var domainItems []domain.OrderItem
	for _, item := range req.Items {
		domainItem, err := domain.NewOrderItem(item.ProductID, item.Quantity, item.UnitPrice)
		if err != nil {
			return nil, fmt.Errorf("invalid item data: %w", err)
		}
		domainItems = append(domainItems, *domainItem)
	}

	// Create domain order
	order, err := domain.NewOrder(req.CustomerID, domainItems)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Save to repository
	if err := s.repo.Save(order); err != nil {
		return nil, fmt.Errorf("failed to save order: %w", err)
	}

	return s.orderToResponse(order), nil
}

// GetOrderByID retrieves an order by its ID
func (s *OrderService) GetOrderByID(orderID string) (*OrderResponse, error) {
	if orderID == "" {
		return nil, errors.New("order ID cannot be empty")
	}

	order, err := s.repo.FindByID(orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}

	return s.orderToResponse(order), nil
}

// ListOrders retrieves all orders with optional status filtering
func (s *OrderService) ListOrders(statusFilter *domain.OrderStatus) ([]OrderListResponse, error) {
	orders, err := s.repo.FindAll(statusFilter)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve orders: %w", err)
	}

	var response []OrderListResponse
	for _, order := range orders {
		response = append(response, s.orderToListResponse(order))
	}

	return response, nil
}

// UpdateOrderStatus updates the status of an order
func (s *OrderService) UpdateOrderStatus(orderID string, newStatus domain.OrderStatus) (*OrderResponse, error) {
	if orderID == "" {
		return nil, errors.New("order ID cannot be empty")
	}

	// Retrieve the order
	order, err := s.repo.FindByID(orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}

	// Update status with validation
	if err := order.UpdateStatus(newStatus); err != nil {
		return nil, fmt.Errorf("invalid status transition: %w", err)
	}

	// Save updated order
	if err := s.repo.Save(order); err != nil {
		return nil, fmt.Errorf("failed to save order: %w", err)
	}

	return s.orderToResponse(order), nil
}

// CancelOrder cancels an order if it's in PENDING status
func (s *OrderService) CancelOrder(orderID string) (*OrderResponse, error) {
	if orderID == "" {
		return nil, errors.New("order ID cannot be empty")
	}

	// Retrieve the order
	order, err := s.repo.FindByID(orderID)
	if err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}

	// Validate that order is in PENDING status
	if order.Status != domain.StatusPending {
		return nil, fmt.Errorf("cannot cancel order: order is in %s status, only PENDING orders can be cancelled", order.Status)
	}

	// Update status to CANCELLED
	if err := order.UpdateStatus(domain.StatusCancelled); err != nil {
		return nil, fmt.Errorf("failed to cancel order: %w", err)
	}

	// Save updated order
	if err := s.repo.Save(order); err != nil {
		return nil, fmt.Errorf("failed to save cancelled order: %w", err)
	}

	return s.orderToResponse(order), nil
}

// validateCreateOrderRequest validates the create order request
func (s *OrderService) validateCreateOrderRequest(req CreateOrderRequest) error {
	if req.CustomerID == "" {
		return errors.New("customer ID cannot be empty")
	}

	if len(req.Items) == 0 {
		return errors.New("order must contain at least one item")
	}

	for i, item := range req.Items {
		if item.ProductID == "" {
			return fmt.Errorf("item %d: product ID cannot be empty", i)
		}
		if item.Quantity <= 0 {
			return fmt.Errorf("item %d: quantity must be positive", i)
		}
		if item.UnitPrice <= 0 {
			return fmt.Errorf("item %d: unit price must be positive", i)
		}
	}

	return nil
}

// orderToResponse converts a domain order to response format
func (s *OrderService) orderToResponse(order *domain.Order) *OrderResponse {
	var items []OrderItemResponse
	for _, item := range order.Items {
		items = append(items, OrderItemResponse{
			ProductID:  item.ProductID,
			Quantity:   item.Quantity,
			UnitPrice:  item.UnitPrice,
			TotalPrice: item.TotalPrice,
		})
	}

	return &OrderResponse{
		ID:          order.ID,
		CustomerID:  order.CustomerID,
		Items:       items,
		Status:      order.Status,
		CreatedAt:   order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   order.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		TotalAmount: order.TotalAmount,
	}
}

// orderToListResponse converts a domain order to list response format
func (s *OrderService) orderToListResponse(order *domain.Order) OrderListResponse {
	return OrderListResponse{
		ID:          order.ID,
		CustomerID:  order.CustomerID,
		Status:      order.Status,
		CreatedAt:   order.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		TotalAmount: order.TotalAmount,
		ItemCount:   len(order.Items),
	}
}