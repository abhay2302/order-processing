package service

import (
	"fmt"
	"log"
	"order-processing-system/internal/domain"
	"order-processing-system/internal/repository"
)

// BackgroundService handles automated order processing
type BackgroundService struct {
	repo         repository.OrderRepository
	orderService *OrderService
}

// NewBackgroundService creates a new background service
func NewBackgroundService(repo repository.OrderRepository, orderService *OrderService) *BackgroundService {
	return &BackgroundService{
		repo:         repo,
		orderService: orderService,
	}
}

// ProcessingResult represents the result of a background processing run
type ProcessingResult struct {
	ProcessedCount int      `json:"processed_count"`
	ErrorCount     int      `json:"error_count"`
	Errors         []string `json:"errors,omitempty"`
}

// ProcessPendingOrders processes all PENDING orders and updates them to PROCESSING status
func (bs *BackgroundService) ProcessPendingOrders() *ProcessingResult {
	result := &ProcessingResult{
		ProcessedCount: 0,
		ErrorCount:     0,
		Errors:         []string{},
	}

	// Find all PENDING orders
	pendingOrders, err := bs.repo.FindByStatus(domain.StatusPending)
	if err != nil {
		errorMsg := fmt.Sprintf("Failed to retrieve pending orders: %v", err)
		log.Printf("Background processing error: %s", errorMsg)
		result.ErrorCount++
		result.Errors = append(result.Errors, errorMsg)
		return result
	}

	log.Printf("Background processing: Found %d pending orders", len(pendingOrders))

	// Process each pending order
	for _, order := range pendingOrders {
		if err := bs.processOrder(order); err != nil {
			errorMsg := fmt.Sprintf("Failed to process order %s: %v", order.ID, err)
			log.Printf("Background processing error: %s", errorMsg)
			result.ErrorCount++
			result.Errors = append(result.Errors, errorMsg)
			continue
		}
		result.ProcessedCount++
		log.Printf("Background processing: Successfully processed order %s", order.ID)
	}

	log.Printf("Background processing completed: %d processed, %d errors", 
		result.ProcessedCount, result.ErrorCount)
	
	return result
}

// processOrder processes a single order from PENDING to PROCESSING
func (bs *BackgroundService) processOrder(order *domain.Order) error {
	// Verify order is in PENDING status
	if order.Status != domain.StatusPending {
		return fmt.Errorf("order %s is not in PENDING status (current: %s)", order.ID, order.Status)
	}

	// Update status to PROCESSING
	if err := order.UpdateStatus(domain.StatusProcessing); err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}

	// Save the updated order
	if err := bs.repo.Save(order); err != nil {
		return fmt.Errorf("failed to save processed order: %w", err)
	}

	return nil
}

// GetPendingOrderCount returns the number of orders in PENDING status
func (bs *BackgroundService) GetPendingOrderCount() (int, error) {
	pendingOrders, err := bs.repo.FindByStatus(domain.StatusPending)
	if err != nil {
		return 0, fmt.Errorf("failed to count pending orders: %w", err)
	}
	return len(pendingOrders), nil
}

// GetProcessingOrderCount returns the number of orders in PROCESSING status
func (bs *BackgroundService) GetProcessingOrderCount() (int, error) {
	processingOrders, err := bs.repo.FindByStatus(domain.StatusProcessing)
	if err != nil {
		return 0, fmt.Errorf("failed to count processing orders: %w", err)
	}
	return len(processingOrders), nil
}