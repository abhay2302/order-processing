package domain

import (
	"testing"
)

func TestStateMachine_CanTransition(t *testing.T) {
	sm := GetStateMachine()

	tests := []struct {
		name        string
		currentStatus OrderStatus
		newStatus     OrderStatus
		want          bool
	}{
		// Valid transitions from PENDING
		{"PENDING to PROCESSING", StatusPending, StatusProcessing, true},
		{"PENDING to CANCELLED", StatusPending, StatusCancelled, true},
		
		// Invalid transitions from PENDING
		{"PENDING to SHIPPED", StatusPending, StatusShipped, false},
		{"PENDING to DELIVERED", StatusPending, StatusDelivered, false},
		
		// Valid transitions from PROCESSING
		{"PROCESSING to SHIPPED", StatusProcessing, StatusShipped, true},
		
		// Invalid transitions from PROCESSING
		{"PROCESSING to PENDING", StatusProcessing, StatusPending, false},
		{"PROCESSING to CANCELLED", StatusProcessing, StatusCancelled, false},
		{"PROCESSING to DELIVERED", StatusProcessing, StatusDelivered, false},
		
		// Valid transitions from SHIPPED
		{"SHIPPED to DELIVERED", StatusShipped, StatusDelivered, true},
		
		// Invalid transitions from SHIPPED
		{"SHIPPED to PENDING", StatusShipped, StatusPending, false},
		{"SHIPPED to PROCESSING", StatusShipped, StatusProcessing, false},
		{"SHIPPED to CANCELLED", StatusShipped, StatusCancelled, false},
		
		// Terminal states - no transitions allowed
		{"DELIVERED to any", StatusDelivered, StatusPending, false},
		{"CANCELLED to any", StatusCancelled, StatusPending, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sm.CanTransition(tt.currentStatus, tt.newStatus); got != tt.want {
				t.Errorf("StateMachine.CanTransition() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStateMachine_GetValidTransitions(t *testing.T) {
	sm := GetStateMachine()

	tests := []struct {
		name          string
		currentStatus OrderStatus
		wantCount     int
	}{
		{"PENDING transitions", StatusPending, 2},
		{"PROCESSING transitions", StatusProcessing, 1},
		{"SHIPPED transitions", StatusShipped, 1},
		{"DELIVERED transitions", StatusDelivered, 0},
		{"CANCELLED transitions", StatusCancelled, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transitions := sm.GetValidTransitions(tt.currentStatus)
			if len(transitions) != tt.wantCount {
				t.Errorf("StateMachine.GetValidTransitions() count = %v, want %v", len(transitions), tt.wantCount)
			}
		})
	}
}

func TestStateMachine_IsTerminalState(t *testing.T) {
	sm := GetStateMachine()

	tests := []struct {
		name   string
		status OrderStatus
		want   bool
	}{
		{"PENDING is not terminal", StatusPending, false},
		{"PROCESSING is not terminal", StatusProcessing, false},
		{"SHIPPED is not terminal", StatusShipped, false},
		{"DELIVERED is terminal", StatusDelivered, true},
		{"CANCELLED is terminal", StatusCancelled, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sm.IsTerminalState(tt.status); got != tt.want {
				t.Errorf("StateMachine.IsTerminalState() = %v, want %v", got, tt.want)
			}
		})
	}
}