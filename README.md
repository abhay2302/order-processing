# Order Processing System

An e-commerce order processing system built in Go that manages customer orders throughout their lifecycle.

## Project Structure

```
.
├── go.mod                          # Go module definition
├── main.go                         # Main application entry point
├── internal/
│   └── domain/                     # Domain layer with business logic
│       ├── order.go                # Order and OrderItem domain models
│       ├── order_test.go           # Unit tests for order models
│       ├── state_machine.go        # Order status state machine
│       └── state_machine_test.go   # Unit tests for state machine
└── README.md                       # This file
```

## Domain Models

### Order
- Represents a customer order with multiple items
- Supports order creation, status updates, and item management
- Automatically calculates total amounts
- Validates business rules and state transitions

### OrderItem
- Represents individual products within an order
- Includes product ID, quantity, unit price, and calculated total
- Validates positive quantities and prices

### OrderStatus
- Enum representing order states: PENDING, PROCESSING, SHIPPED, DELIVERED, CANCELLED
- Managed through a state machine with defined transition rules

### State Machine
- Enforces valid order status transitions
- Prevents invalid state changes
- Supports terminal states (DELIVERED, CANCELLED)

## Running Tests

```bash
# Run all domain tests
go test ./internal/domain -v

# Run the application
go run main.go
```

## Features Implemented

- ✅ Order creation with validation
- ✅ Order item management
- ✅ Status state machine with transition validation
- ✅ Comprehensive unit test coverage
- ✅ Domain-driven design architecture
- ✅ Clean separation of concerns

## Requirements Satisfied

- **1.1, 1.2**: Order creation with unique ID and PENDING status
- **4.1**: Order status enumeration (PENDING, PROCESSING, SHIPPED, DELIVERED, CANCELLED)
- **4.2**: Status transition validation through state machine

This foundation provides the core domain models and business logic for the order processing system.