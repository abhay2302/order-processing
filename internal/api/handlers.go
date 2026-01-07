package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"order-processing-system/internal/domain"
	"order-processing-system/internal/service"
	"strings"
)

// OrderHandler handles HTTP requests for order operations
type OrderHandler struct {
	orderService      *service.OrderService
	backgroundService *service.BackgroundService
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(orderService *service.OrderService, backgroundService *service.BackgroundService) *OrderHandler {
	return &OrderHandler{
		orderService:      orderService,
		backgroundService: backgroundService,
	}
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

// ErrorDetail contains error information
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// CreateOrder handles POST /orders
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	var req service.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON format", err.Error())
		return
	}

	order, err := h.orderService.CreateOrder(req)
	if err != nil {
		if strings.Contains(err.Error(), "invalid order data") {
			h.writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Invalid order data", err.Error())
		} else {
			h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create order", err.Error())
		}
		return
	}

	h.writeJSON(w, http.StatusCreated, order)
}

// GetOrder handles GET /orders/{id}
func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	orderID := h.extractOrderID(r.URL.Path)
	if orderID == "" {
		h.writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Order ID is required", "")
		return
	}

	order, err := h.orderService.GetOrderByID(orderID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "Order not found", err.Error())
		} else {
			h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve order", err.Error())
		}
		return
	}

	h.writeJSON(w, http.StatusOK, order)
}

// ListOrders handles GET /orders
func (h *OrderHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	// Parse status filter from query parameters
	var statusFilter *domain.OrderStatus
	statusParam := r.URL.Query().Get("status")
	if statusParam != "" {
		status := domain.OrderStatus(statusParam)
		// Validate status
		validStatuses := []domain.OrderStatus{
			domain.StatusPending, domain.StatusProcessing, 
			domain.StatusShipped, domain.StatusDelivered, domain.StatusCancelled,
		}
		isValid := false
		for _, validStatus := range validStatuses {
			if status == validStatus {
				isValid = true
				break
			}
		}
		if !isValid {
			h.writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Invalid status filter", 
				fmt.Sprintf("Status must be one of: %v", validStatuses))
			return
		}
		statusFilter = &status
	}

	orders, err := h.orderService.ListOrders(statusFilter)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list orders", err.Error())
		return
	}

	h.writeJSON(w, http.StatusOK, orders)
}

// UpdateOrderStatus handles PUT /orders/{id}/status
func (h *OrderHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	orderID := h.extractOrderID(r.URL.Path)
	if orderID == "" {
		h.writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Order ID is required", "")
		return
	}

	var req struct {
		Status domain.OrderStatus `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "INVALID_JSON", "Invalid JSON format", err.Error())
		return
	}

	order, err := h.orderService.UpdateOrderStatus(orderID, req.Status)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "Order not found", err.Error())
		} else if strings.Contains(err.Error(), "invalid status transition") {
			h.writeError(w, http.StatusBadRequest, "INVALID_STATE_TRANSITION", "Invalid status transition", err.Error())
		} else {
			h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update order status", err.Error())
		}
		return
	}

	h.writeJSON(w, http.StatusOK, order)
}

// CancelOrder handles POST /orders/{id}/cancel
func (h *OrderHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	orderID := h.extractOrderID(r.URL.Path)
	if orderID == "" {
		h.writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Order ID is required", "")
		return
	}

	order, err := h.orderService.CancelOrder(orderID)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			h.writeError(w, http.StatusNotFound, "NOT_FOUND", "Order not found", err.Error())
		} else if strings.Contains(err.Error(), "cannot cancel order") {
			h.writeError(w, http.StatusBadRequest, "BUSINESS_RULE_VIOLATION", "Cannot cancel order", err.Error())
		} else {
			h.writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to cancel order", err.Error())
		}
		return
	}

	h.writeJSON(w, http.StatusOK, order)
}

// ProcessPendingOrders handles POST /admin/process-pending
func (h *OrderHandler) ProcessPendingOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	result := h.backgroundService.ProcessPendingOrders()
	h.writeJSON(w, http.StatusOK, result)
}

// HealthCheck handles GET /health
func (h *OrderHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
		return
	}

	pendingCount, _ := h.backgroundService.GetPendingOrderCount()
	processingCount, _ := h.backgroundService.GetProcessingOrderCount()

	health := map[string]interface{}{
		"status":            "healthy",
		"pending_orders":    pendingCount,
		"processing_orders": processingCount,
	}

	h.writeJSON(w, http.StatusOK, health)
}

// Helper methods

func (h *OrderHandler) extractOrderID(path string) string {
	// Extract order ID from paths like "/orders/123" or "/orders/123/status" or "/orders/123/cancel"
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) >= 2 && parts[0] == "orders" {
		return parts[1]
	}
	return ""
}

func (h *OrderHandler) writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
	}
}

func (h *OrderHandler) writeError(w http.ResponseWriter, statusCode int, code, message, details string) {
	errorResponse := ErrorResponse{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
	}
	h.writeJSON(w, statusCode, errorResponse)
}