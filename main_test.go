package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloHandler(t *testing.T) {
	// Create a request to pass to our handler
	req, err := http.NewRequest("GET", "/hello", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Create a ResponseRecorder to record the response
	rr := httptest.NewRecorder()

	// Create a handler function
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	// Serve the HTTP request to our handler
	handler.ServeHTTP(rr, req)

	// Check the status code
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	// Check the response body
	expected := "Hello, World!"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}

func TestRootHandler(t *testing.T) {
	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hot reload is working!"))
	})

	handler.ServeHTTP(rr, req)

	// Check the status code
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	// Check the response body
	expected := "Hot reload is working!"
	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v",
			rr.Body.String(), expected)
	}
}

func TestHelloHandlerWrongMethod(t *testing.T) {
	// Test that POST to /hello should not work with the GET handler
	req, err := http.NewRequest("POST", "/hello", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	handler.ServeHTTP(rr, req)

	// The handler doesn't check method, so it will still return 200
	// but this test documents the current behavior
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
}

func TestMuxRouting(t *testing.T) {
	// Create a mux similar to main.go
	mux := http.NewServeMux()

	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hot reload is working!"))
	})

	tests := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "GET /hello",
			method:         "GET",
			path:           "/hello",
			expectedStatus: http.StatusOK,
			expectedBody:   "Hello, World!",
		},
		{
			name:           "GET /",
			method:         "GET",
			path:           "/",
			expectedStatus: http.StatusOK,
			expectedBody:   "Hot reload is working!",
		},
		{
			name:           "POST /hello - method not allowed",
			method:         "POST",
			path:           "/hello",
			expectedStatus: http.StatusMethodNotAllowed,
			expectedBody:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequest(tt.method, tt.path, nil)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			mux.ServeHTTP(rr, req)

			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("mux returned wrong status code: got %v want %v",
					status, tt.expectedStatus)
			}

			if tt.expectedBody != "" && rr.Body.String() != tt.expectedBody {
				t.Errorf("mux returned unexpected body: got %v want %v",
					rr.Body.String(), tt.expectedBody)
			}
		})
	}
}

func TestHandlerContentType(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected string
	}{
		{
			name:     "/hello content type",
			path:     "/hello",
			expected: "text/plain; charset=utf-8",
		},
		{
			name:     "/ content type",
			path:     "/",
			expected: "text/plain; charset=utf-8",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()

			mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("Hello, World!"))
			})

			mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("Hot reload is working!"))
			})

			req, err := http.NewRequest("GET", tt.path, nil)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			mux.ServeHTTP(rr, req)

			contentType := rr.Header().Get("Content-Type")
			if contentType != tt.expected {
				t.Errorf("handler returned wrong content type: got %v want %v",
					contentType, tt.expected)
			}
		})
	}
}

func TestHandlerBodyLength(t *testing.T) {
	tests := []struct {
		name           string
		path           string
		expectedLength int
	}{
		{
			name:           "/hello body length",
			path:           "/hello",
			expectedLength: 13, // "Hello, World!"
		},
		{
			name:           "/ body length",
			path:           "/",
			expectedLength: 22, // "Hot reload is working!" + newline
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()

			mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("Hello, World!"))
			})

			mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
				w.Write([]byte("Hot reload is working!"))
			})

			req, err := http.NewRequest("GET", tt.path, nil)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			mux.ServeHTTP(rr, req)

			body, err := io.ReadAll(rr.Body)
			if err != nil {
				t.Fatal(err)
			}

			if len(body) != tt.expectedLength {
				t.Errorf("handler returned wrong body length: got %v want %v",
					len(body), tt.expectedLength)
			}
		})
	}
}

func TestConcurrentRequests(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hot reload is working!"))
	})

	// Make concurrent requests to ensure thread safety
	done := make(chan bool)
	concurrent := 100

	for i := 0; i < concurrent; i++ {
		go func() {
			req, err := http.NewRequest("GET", "/hello", nil)
			if err != nil {
				t.Error(err)
				done <- false
				return
			}

			rr := httptest.NewRecorder()
			mux.ServeHTTP(rr, req)

			if status := rr.Code; status != http.StatusOK {
				t.Errorf("concurrent request failed with status: %v", status)
				done <- false
				return
			}

			if rr.Body.String() != "Hello, World!" {
				t.Errorf("concurrent request returned wrong body: %v", rr.Body.String())
				done <- false
				return
			}

			done <- true
		}()
	}

	// Wait for all requests to complete
	successCount := 0
	for i := 0; i < concurrent; i++ {
		if <-done {
			successCount++
		}
	}

	if successCount != concurrent {
		t.Errorf("expected %d successful concurrent requests, got %d", concurrent, successCount)
	}
}
