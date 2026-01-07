package api

import (
	"fmt"
	"log"
	"net/http"
	"order-processing-system/internal/service"
)

// Server represents the HTTP server
type Server struct {
	handler *OrderHandler
	port    int
}

// NewServer creates a new HTTP server
func NewServer(orderService *service.OrderService, backgroundService *service.BackgroundService, port int) *Server {
	handler := NewOrderHandler(orderService, backgroundService)
	return &Server{
		handler: handler,
		port:    port,
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	mux := http.NewServeMux()
	
	// Register routes
	s.registerRoutes(mux)
	
	// Add logging middleware
	handler := s.loggingMiddleware(mux)
	
	// Add CORS middleware
	handler = s.corsMiddleware(handler)

	addr := fmt.Sprintf(":%d", s.port)
	log.Printf("Starting server on %s", addr)
	log.Printf("Available endpoints:")
	log.Printf("  POST   /orders              - Create order")
	log.Printf("  GET    /orders              - List orders (optional ?status=PENDING)")
	log.Printf("  GET    /orders/{id}         - Get order by ID")
	log.Printf("  PUT    /orders/{id}/status  - Update order status")
	log.Printf("  POST   /orders/{id}/cancel  - Cancel order")
	log.Printf("  POST   /admin/process-pending - Process pending orders")
	log.Printf("  GET    /health              - Health check")
	log.Printf("  GET    /                    - Web interface")
	
	return http.ListenAndServe(addr, handler)
}

// registerRoutes registers all HTTP routes
func (s *Server) registerRoutes(mux *http.ServeMux) {
	// Order endpoints
	mux.HandleFunc("/orders", s.routeOrders)
	mux.HandleFunc("/orders/", s.routeOrdersWithID)
	
	// Admin endpoints
	mux.HandleFunc("/admin/process-pending", s.handler.ProcessPendingOrders)
	
	// Health check
	mux.HandleFunc("/health", s.handler.HealthCheck)
	
	// Web interface
	mux.HandleFunc("/", s.serveWebInterface)
}

// routeOrders handles /orders endpoint
func (s *Server) routeOrders(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		s.handler.CreateOrder(w, r)
	case http.MethodGet:
		s.handler.ListOrders(w, r)
	default:
		s.handler.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
	}
}

// routeOrdersWithID handles /orders/{id} and /orders/{id}/... endpoints
func (s *Server) routeOrdersWithID(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	
	if path == "/orders/" {
		// Handle /orders/ as /orders
		s.routeOrders(w, r)
		return
	}
	
	// Check for specific sub-routes
	if r.Method == http.MethodPut && containsPath(path, "/status") {
		s.handler.UpdateOrderStatus(w, r)
	} else if r.Method == http.MethodPost && containsPath(path, "/cancel") {
		s.handler.CancelOrder(w, r)
	} else if r.Method == http.MethodGet {
		s.handler.GetOrder(w, r)
	} else {
		s.handler.writeError(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed", "")
	}
}

// serveWebInterface serves a simple web interface
func (s *Server) serveWebInterface(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	
	html := `<!DOCTYPE html>
<html>
<head>
    <title>Order Processing System</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .container { max-width: 800px; margin: 0 auto; }
        .section { margin: 20px 0; padding: 20px; border: 1px solid #ddd; border-radius: 5px; }
        .button { background: #007cba; color: white; padding: 10px 20px; border: none; border-radius: 3px; cursor: pointer; margin: 5px; }
        .button:hover { background: #005a87; }
        .form-group { margin: 10px 0; }
        label { display: block; margin-bottom: 5px; }
        input, select, textarea { width: 100%; padding: 8px; margin-bottom: 10px; border: 1px solid #ddd; border-radius: 3px; }
        .response { background: #f5f5f5; padding: 10px; border-radius: 3px; margin-top: 10px; white-space: pre-wrap; }
        .error { background: #ffebee; color: #c62828; }
        .success { background: #e8f5e8; color: #2e7d32; }
    </style>
</head>
<body>
    <div class="container">
        <h1>Order Processing System</h1>
        
        <div class="section">
            <h2>Create Order</h2>
            <div class="form-group">
                <label>Customer ID:</label>
                <input type="text" id="customerId" value="customer-123" />
            </div>
            <div class="form-group">
                <label>Product ID:</label>
                <input type="text" id="productId" value="product-456" />
            </div>
            <div class="form-group">
                <label>Quantity:</label>
                <input type="number" id="quantity" value="2" />
            </div>
            <div class="form-group">
                <label>Unit Price:</label>
                <input type="number" id="unitPrice" step="0.01" value="25.99" />
            </div>
            <button class="button" onclick="createOrder()">Create Order</button>
            <div id="createResponse" class="response" style="display:none;"></div>
        </div>
        
        <div class="section">
            <h2>List Orders</h2>
            <div class="form-group">
                <label>Status Filter (optional):</label>
                <select id="statusFilter">
                    <option value="">All Orders</option>
                    <option value="PENDING">PENDING</option>
                    <option value="PROCESSING">PROCESSING</option>
                    <option value="SHIPPED">SHIPPED</option>
                    <option value="DELIVERED">DELIVERED</option>
                    <option value="CANCELLED">CANCELLED</option>
                </select>
            </div>
            <button class="button" onclick="listOrders()">List Orders</button>
            <div id="listResponse" class="response" style="display:none;"></div>
        </div>
        
        <div class="section">
            <h2>Get Order</h2>
            <div class="form-group">
                <label>Order ID:</label>
                <input type="text" id="getOrderId" placeholder="Enter order ID" />
            </div>
            <button class="button" onclick="getOrder()">Get Order</button>
            <div id="getResponse" class="response" style="display:none;"></div>
        </div>
        
        <div class="section">
            <h2>Cancel Order</h2>
            <div class="form-group">
                <label>Order ID:</label>
                <input type="text" id="cancelOrderId" placeholder="Enter order ID" />
            </div>
            <button class="button" onclick="cancelOrder()">Cancel Order</button>
            <div id="cancelResponse" class="response" style="display:none;"></div>
        </div>
        
        <div class="section">
            <h2>Admin Actions</h2>
            <button class="button" onclick="processPending()">Process Pending Orders</button>
            <button class="button" onclick="healthCheck()">Health Check</button>
            <div id="adminResponse" class="response" style="display:none;"></div>
        </div>
    </div>

    <script>
        async function apiCall(method, url, body = null) {
            try {
                const options = {
                    method: method,
                    headers: { 'Content-Type': 'application/json' }
                };
                if (body) options.body = JSON.stringify(body);
                
                const response = await fetch(url, options);
                const data = await response.json();
                return { status: response.status, data: data };
            } catch (error) {
                return { status: 0, data: { error: { message: error.message } } };
            }
        }

        function showResponse(elementId, result, isSuccess = null) {
            const element = document.getElementById(elementId);
            element.style.display = 'block';
            element.textContent = JSON.stringify(result.data, null, 2);
            
            if (isSuccess === null) {
                isSuccess = result.status >= 200 && result.status < 300;
            }
            
            element.className = 'response ' + (isSuccess ? 'success' : 'error');
        }

        async function createOrder() {
            const body = {
                customer_id: document.getElementById('customerId').value,
                items: [{
                    product_id: document.getElementById('productId').value,
                    quantity: parseInt(document.getElementById('quantity').value),
                    unit_price: parseFloat(document.getElementById('unitPrice').value)
                }]
            };
            const result = await apiCall('POST', '/orders', body);
            showResponse('createResponse', result);
        }

        async function listOrders() {
            const status = document.getElementById('statusFilter').value;
            const url = status ? '/orders?status=' + status : '/orders';
            const result = await apiCall('GET', url);
            showResponse('listResponse', result);
        }

        async function getOrder() {
            const orderId = document.getElementById('getOrderId').value;
            if (!orderId) {
                showResponse('getResponse', { data: { error: { message: 'Order ID is required' } } }, false);
                return;
            }
            const result = await apiCall('GET', '/orders/' + orderId);
            showResponse('getResponse', result);
        }

        async function cancelOrder() {
            const orderId = document.getElementById('cancelOrderId').value;
            if (!orderId) {
                showResponse('cancelResponse', { data: { error: { message: 'Order ID is required' } } }, false);
                return;
            }
            const result = await apiCall('POST', '/orders/' + orderId + '/cancel');
            showResponse('cancelResponse', result);
        }

        async function processPending() {
            const result = await apiCall('POST', '/admin/process-pending');
            showResponse('adminResponse', result);
        }

        async function healthCheck() {
            const result = await apiCall('GET', '/health');
            showResponse('adminResponse', result);
        }
    </script>
</body>
</html>`
	
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(html))
}

// Middleware

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		
		next.ServeHTTP(w, r)
	})
}

// Helper functions

func containsPath(fullPath, subPath string) bool {
	return len(fullPath) > len(subPath) && fullPath[len(fullPath)-len(subPath):] == subPath
}