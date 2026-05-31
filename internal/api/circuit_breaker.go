package api

import (
	"log"
	"sync"
	"time"
)

type States string

const (
	OPEN 		States = "open" // Cannot make request
	HALF_OPEN 	States = "half_open"
	CLOSED		States = "closed" // Can Make request
)

const FAILURE_THRESHOLD int = 1
const RETRY_DURATION time.Duration = time.Second * 2

type Circuit struct {
	State 				States
	FailureCount 		int
 	LastRequestLatency 	int
	LastFailureTime		time.Time
	mu					sync.RWMutex
}

type CircuitBreaker struct {
	circuits 	map[string]*Circuit
}

// provider circuits to track states
func NewCircuitBreaker() *CircuitBreaker {
	return &CircuitBreaker{
		circuits: make(map[string]*Circuit),
	}
}

// Registers a provider name
func (cb *CircuitBreaker) Register(name string) bool {
	cb.circuits[name] = &Circuit{
		State: CLOSED,
		FailureCount: 0,
		LastRequestLatency: 0,
	}

	return true
}

func (cb *CircuitBreaker) get(name string) *Circuit {
	return cb.circuits[name]
}

// Check if a provider can make a request or not based on state
func (cb *CircuitBreaker) CanRequest(name string) bool {
	
	c := cb.get(name)

	c.mu.RLock()

	defer c.mu.RUnlock()

	log.Printf("%s state: %s", name, c.State)

	switch c.State {
	case CLOSED:
		return true

	case HALF_OPEN:
		return true

	case OPEN:
		// In an open state Try again last failure time is >= RETRY_DURATION
		return time.Since(c.LastFailureTime) >= RETRY_DURATION 
	}

	return false
}

// Record a request failure
func (cb *CircuitBreaker) RecordFailure(name string) bool {

	c := cb.get(name)

	c.mu.Lock()

	defer c.mu.Unlock()

	c.FailureCount++
	c.LastFailureTime = time.Now()

	log.Printf("Recording failure for %s", name)

	// If circuit is half open, update to open (stop requests) since request failed
	if c.State == HALF_OPEN {
		c.State = OPEN
		
		log.Printf("%s state updated to OPEN", name)

		return true
	}

	// If circuit is closed (allowing request) and failure count is above failure threshold
	// update to open (stop requests)
	if c.State == CLOSED {

		c.State = OPEN

		log.Printf("%s state updated to CLOSED", name)

		return true
	}

	// If circuit is open (not allowing request) ignore because requests are already not allowed

	return true
}
 
// Record a successful request
func (cb *CircuitBreaker) RecordSuccess(name string) bool {

	c := cb.get(name)

	c.mu.Lock()

	defer c.mu.Unlock()

	c.FailureCount = 0
	c.LastFailureTime = time.Now()

	log.Printf("Recording success for %s", name)

	// If circuit is open (not allowing requests), update to half open (allow some requests)
	if c.State == OPEN {	
		c.State = HALF_OPEN
			
		log.Printf("%s state updated to OPEN", name)

		return true
	}

	// If circuit is half open, update to closed (allow requests)
	if c.State == HALF_OPEN {
		// Improvement tip: Add success count and threshold for updating from half_open to closed
		c.State = CLOSED

		log.Printf("%s state updated to CLOSED", name)

		return true
	}

	// If circuit is closed (allowing request) ignore because requests are already allowed
	
	return true
}