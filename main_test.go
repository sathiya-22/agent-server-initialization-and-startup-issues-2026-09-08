package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(healthHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var agentStatus AgentStatus
	if err := json.NewDecoder(rr.Body).Decode(&agentStatus); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}

	if agentStatus.Status != "UP" {
		t.Errorf("expected status 'UP', got '%s'", agentStatus.Status)
	}
}

func TestReadinessHandlerNotReady(t *testing.T) {
	// Ensure agent starts in not ready state for test
	setReady(false)
	setInitError(nil)

	req, err := http.NewRequest("GET", "/ready", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(readinessHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusServiceUnavailable {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusServiceUnavailable)
	}

	var agentStatus AgentStatus
	if err := json.NewDecoder(rr.Body).Decode(&agentStatus); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}

	if agentStatus.Status != "NOT_READY" {
		t.Errorf("expected status 'NOT_READY', got '%s'", agentStatus.Status)
	}
}

func TestReadinessHandlerReady(t *testing.T) {
	// Set agent to ready state
	setReady(true)
	setInitError(nil)
	defer setReady(false) // clean up

	req, err := http.NewRequest("GET", "/ready", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(readinessHandler)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var agentStatus AgentStatus
	if err := json.NewDecoder(rr.Body).Decode(&agentStatus); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}

	if agentStatus.Status != "READY" {
		t.Errorf("expected status 'READY', got '%s'", agentStatus.Status)
	}
}
