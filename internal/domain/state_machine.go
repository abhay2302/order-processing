package domain

import "sync"

// StateMachine manages valid order status transitions
type StateMachine struct {
	transitions map[OrderStatus][]OrderStatus
}

var (
	stateMachine *StateMachine
	once         sync.Once
)

// GetStateMachine returns the singleton state machine instance
func GetStateMachine() *StateMachine {
	once.Do(func() {
		stateMachine = &StateMachine{
			transitions: map[OrderStatus][]OrderStatus{
				StatusPending: {
					StatusProcessing, // automatic via background job
					StatusCancelled,  // customer cancellation
				},
				StatusProcessing: {
					StatusShipped, // manual update
				},
				StatusShipped: {
					StatusDelivered, // manual update
				},
				// Terminal states - no transitions allowed
				StatusDelivered: {},
				StatusCancelled: {},
			},
		}
	})
	return stateMachine
}

// CanTransition checks if a transition from current status to new status is valid
func (sm *StateMachine) CanTransition(currentStatus, newStatus OrderStatus) bool {
	allowedTransitions, exists := sm.transitions[currentStatus]
	if !exists {
		return false
	}

	for _, allowedStatus := range allowedTransitions {
		if allowedStatus == newStatus {
			return true
		}
	}
	return false
}

// GetValidTransitions returns all valid transitions from the current status
func (sm *StateMachine) GetValidTransitions(currentStatus OrderStatus) []OrderStatus {
	transitions, exists := sm.transitions[currentStatus]
	if !exists {
		return []OrderStatus{}
	}
	return transitions
}

// IsTerminalState checks if the given status is a terminal state
func (sm *StateMachine) IsTerminalState(status OrderStatus) bool {
	transitions, exists := sm.transitions[status]
	return exists && len(transitions) == 0
}