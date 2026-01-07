package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"order-processing-system/internal/repository"
	"order-processing-system/internal/service"
	"testing"
)

func createTestHandler() *OrderHandler {
	repo := repository.NewInMemoryOrderRepository()
	orderService := service.NewOrderService(repo)
	backgroundService := service.NewBackgroundService(repo, orderService)
	return NewOrderHandler(orderService, backgroundService)
}

func TestOrderHandler_CreateOrder(t *testing.T) {
	handler := createTestHandler()

	// Test valid order creation
	orderReq := service.CreateOrderRequest{
		CustomerID: "customer-1",
		Items: []service.CreateOrderItemRequest{
			{
				ProductID: "product-1",
				Quantity:  2,
				UnitPrice: 10.50,
			},
		},
	}

	body, _ := json.Marshal(orderReq)
	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.CreateOrder(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("CreateOrder() status = %v, want %v", w.Code, http.StatusCreated)
	}

	var response service.OrderResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if response.CustomerID != orderReq.CustomerID {
		t.Errorf("Response CustomerID = %v, want %v", response.CustomerID, orderReq.CustomerID)
	}
}

func TestOrderHandler_CreateOrder_InvalidJSON(t *testing.T) {
	handler := createTestHandler()

	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader([]byte("invalid json")))
	w := httptest.NewRecorder()

	handler.CreateOrder(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("CreateOrder() status = %v, want %v", w.Code, http.StatusBadRequest)
	}

	var response ErrorResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Errorf("Failed to decode error response: %v", err)
	}

	if response.Error.Code != "INVALID_JSON" {
		t.Errorf("Error code = %v, want INVALID_JSON", response.Error.Code)
	}
}

func TestOrderHandler_GetOrder(t *testing.T) {
	handler := createTestHandler()

	// Create an order first
	orderReq := service.CreateOrderRequest{
		CustomerID: "customer-1",
		Items: []service.CreateOrderItemRequest{
			{ProductID: "product-1", Quantity: 1, UnitPrice: 10.00},
		},
	}

	body, _ := json.Marshal(orderReq)
	createReq := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(body))
	createW := httptest.NewRecorder()
	handler.CreateOrder(createW, createReq)

	var createdOrder service.OrderResponse
	json.NewDecoder(createW.Body).Decode(&createdOrder)

	// Test getting the order
	getReq := httptest.NewRequest(http.MethodGet, "/orders/"+createdOrder.ID, nil)
	getW := httptest.NewRecorder()

	handler.GetOrder(getW, getReq)

	if getW.Code != http.StatusOK {
		t.Errorf("GetOrder() status = %v, want %v", getW.Code, http.StatusOK)
	}

	var response service.OrderResponse
	if err := json.NewDecoder(getW.Body).Decode(&response); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if response.ID != createdOrder.ID {
		t.Errorf("Response ID = %v, want %v", response.ID, createdOrder.ID)
	}
}

func TestOrderHandler_GetOrder_NotFound(t *testing.T) {
	handler := createTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/orders/non-existent", nil)
	w := httptest.NewRecorder()

	handler.GetOrder(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("GetOrder() status = %v, want %v", w.Code, http.StatusNotFound)
	}

	var response ErrorResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Errorf("Failed to decode error response: %v", err)
	}

	if response.Error.Code != "NOT_FOUND" {
		t.Errorf("Error code = %v, want NOT_FOUND", response.Error.Code)
	}
}

func TestOrderHandler_ListOrders(t *testing.T) {
	handler := createTestHandler()

	// Create some orders
	orderReq := service.CreateOrderRequest{
		CustomerID: "customer-1",
		Items: []service.CreateOrderItemRequest{
			{ProductID: "product-1", Quantity: 1, UnitPrice: 10.00},
		},
	}

	body, _ := json.Marshal(orderReq)
	for i := 0; i < 2; i++ {
		createReq := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(body))
		createW := httptest.NewRecorder()
		handler.CreateOrder(createW, createReq)
	}

	// Test listing all orders
	req := httptest.NewRequest(http.MethodGet, "/orders", nil)
	w := httptest.NewRecorder()

	handler.ListOrders(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("ListOrders() status = %v, want %v", w.Code, http.StatusOK)
	}

	var response []service.OrderListResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if len(response) != 2 {
		t.Errorf("Response length = %v, want 2", len(response))
	}
}

func TestOrderHandler_HealthCheck(t *testing.T) {
	handler := createTestHandler()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	handler.HealthCheck(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("HealthCheck() status = %v, want %v", w.Code, http.StatusOK)
	}

	var response map[string]interface{}
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if response["status"] != "healthy" {
		t.Errorf("Health status = %v, want healthy", response["status"])
	}
}

func TestOrderHandler_ExtractOrderID(t *testing.T) {
	handler := createTestHandler()

	tests := []struct {
		path     string
		expected string
	}{
		{"/orders/123", "123"},
		{"/orders/abc-def-456", "abc-def-456"},
		{"/orders/123/status", "123"},
		{"/orders/123/cancel", "123"},
		{"/orders", ""},
		{"/other/123", ""},
	}

	for _, tt := range tests {
		result := handler.extractOrderID(tt.path)
		if result != tt.expected {
			t.Errorf("extractOrderID(%s) = %v, want %v", tt.path, result, tt.expected)
		}
	}
}