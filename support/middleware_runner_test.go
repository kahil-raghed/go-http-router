package support

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"gitlab.com/kahilraghed/go-http-router/interfaces"
)

// --- Test Helper Structures and Mocks ---

// MockMiddleware implements the RequestMiddleware interface and logs its execution order.
type MockMiddleware struct {
	id  string
	log *[]string
}

func (m *MockMiddleware) ServeHTTP(res http.ResponseWriter, req *http.Request, next interfaces.NextFunc) {
	*m.log = append(*m.log, "start:"+m.id)
	// Optionally pass data via request context or headers for testing
	req.Header.Add("X-Middleware-Log", m.id)
	next(res, req)
	*m.log = append(*m.log, "end:"+m.id)
}

// MockFinalHandler acts as the final destination handler.
type MockFinalHandler struct {
	log *[]string
}

func (h *MockFinalHandler) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	*h.log = append(*h.log, "handler:executed")
	fmt.Fprintf(res, "Request complete. Logs: %s", strings.Join(*h.log, ","))
}

// --- Test Cases ---

func TestMiddlewareRunnerExecutionOrder(t *testing.T) {
	// This slice will record the order of operations
	var executionLog []string

	// Create instances of mock middlewares
	mw1 := &MockMiddleware{id: "MW1", log: &executionLog}
	mw2 := &MockMiddleware{id: "MW2", log: &executionLog}
	mw3 := &MockMiddleware{id: "MW3", log: &executionLog}

	// Create the final handler
	finalHandler := &MockFinalHandler{log: &executionLog}

	// Initialize the runner
	runner := NewMiddlewareRunner([]interfaces.RequestMiddleware{mw1, mw2, mw3}, finalHandler)

	// Setup a dummy HTTP request and recorder
	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	// Run the middleware chain
	runner.ServeHTTP(rr, req)

	// Define the expected sequence of execution
	expectedLog := []string{
		"start:MW1",
		"start:MW2",
		"start:MW3",
		"handler:executed",
		"end:MW3",
		"end:MW2",
		"end:MW1",
	}

	// Verify the log matches the expected order
	if len(executionLog) != len(expectedLog) {
		t.Errorf("Log length mismatch. Expected %d entries, got %d. Log: %v", len(expectedLog), len(executionLog), executionLog)
	}

	for i, actual := range executionLog {
		if actual != expectedLog[i] {
			t.Errorf("Execution order mismatch at index %d. Expected '%s', got '%s'", i, expectedLog[i], actual)
		}
	}

	// Optional: Check the HTTP response body
	expectedBodySubstring := "Request complete."
	if !strings.Contains(rr.Body.String(), expectedBodySubstring) {
		t.Errorf("Handler response missing expected body content")
	}
}

func TestMiddlewareRunnerEmptyChain(t *testing.T) {
	var executionLog []string

	finalHandler := http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
		executionLog = append(executionLog, "handler:executed_directly")
		res.WriteHeader(http.StatusOK)
	})
	runner := NewMiddlewareRunner([]interfaces.RequestMiddleware{}, finalHandler) // Empty slice

	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	runner.ServeHTTP(rr, req)

	expectedLog := []string{"handler:executed_directly"}
	if fmt.Sprint(executionLog) != fmt.Sprint(expectedLog) {
		t.Errorf("Empty chain failed to call handler directly. Got: %v", executionLog)
	}
	if rr.Code != http.StatusOK {
		t.Errorf("Handler did not return OK status.")
	}
}
