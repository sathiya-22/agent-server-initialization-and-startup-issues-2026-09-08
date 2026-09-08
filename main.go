package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"
)

// AgentStatus represents the overall status of the agent.
type AgentStatus struct {
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

// readinessMux protects the 'ready' state
var (
	ready     bool
	readyMux  sync.RWMutex
	initError error // To store any error encountered during initialization
)

func setReady(state bool) {
	readyMux.Lock()
	defer readyMux.Unlock()
	ready = state
}

func isReady() bool {
	readyMux.RLock()
	defer readyMux.RUnlock()
	return ready
}

func setInitError(err error) {
	readyMux.Lock()
	defer readyMux.Unlock()
	initError = err
}

func getInitError() error {
	readyMux.RLock()
	defer readyMux.RUnlock()
	return initError
}

// simulateAgentInitialization simulates the startup process of an agent.
// In a real scenario, this would involve loading models, connecting to databases,
// validating configurations, etc.
func simulateAgentInitialization() {
	log.Println("Simulating agent initialization...")
	// Simulate a long-running initialization process (e.g., loading a large model)
	time.Sleep(5 * time.Second)

	// In a real application, you'd check for actual initialization success/failure
	// For this prototype, we'll assume success after the sleep.
	if false { // Example of a potential failure
		setInitError(http.ErrServerClosed) // Use a common error for demonstration
		log.Println("Agent initialization failed!")
	} else {
		setReady(true)
		log.Println("Agent initialization complete. Agent is READY.")
	}
}

// healthHandler provides a basic liveness check.
// It indicates if the server itself is running.
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	status := AgentStatus{Status: "UP"}
	json.NewEncoder(w).Encode(status)
	log.Printf("Health check received from %s", r.RemoteAddr)
}

// readinessHandler provides a deeper check, indicating if the agent
// is fully initialized and capable of serving requests.
func readinessHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if err := getInitError(); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		status := AgentStatus{Status: "NOT_READY", Reason: "Initialization failed: " + err.Error()}
		json.NewEncoder(w).Encode(status)
		log.Printf("Readiness check received from %s: NOT READY (initialization error)", r.RemoteAddr)
		return
	}

	if isReady() {
		status := AgentStatus{Status: "READY"}
		json.NewEncoder(w).Encode(status)
		log.Printf("Readiness check received from %s: READY", r.RemoteAddr)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable) // 503 Service Unavailable
		status := AgentStatus{Status: "NOT_READY", Reason: "Agent still initializing"}
		json.NewEncoder(w).Encode(status)
		log.Printf("Readiness check received from %s: NOT READY (still initializing)", r.RemoteAddr)
	}
}

func main() {
	// Start agent initialization in a goroutine
	go simulateAgentInitialization()

	// Define HTTP handlers
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/ready", readinessHandler)

	addr := ":8080"
	log.Printf("Agent readiness probe server starting on %s", addr)
	// Start the HTTP server
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
