package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHelloHandler(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		queryParam     string
		expectedStatus int
		expectedMsg    string
		expectedError  string
	}{
		// Valid cases
		{
			name:           "valid name starting with A",
			method:         "GET",
			queryParam:     "Alice",
			expectedStatus: http.StatusOK,
			expectedMsg:    "Hello Alice",
		},
		// Invalid cases - names starting after M
		{
			name:           "invalid name starting with N",
			method:         "GET",
			queryParam:     "Nancy",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Name must start with A-M",
		},
		// Invalid unicode character tests
		{
			name:           "invalid name starting with German umlaut ö",
			method:         "GET",
			queryParam:     "ömer",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Name must start with A-M",
		},
		// Number character tests
		{
			name:           "invalid name starting with number 1",
			method:         "GET",
			queryParam:     "1Alice",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Name must start with A-M",
		},
		// Edge cases
		{
			name:           "empty name parameter",
			method:         "GET",
			queryParam:     "",
			expectedStatus: http.StatusBadRequest,
			expectedError:  "Name parameter is required",
		},
		// Wrong HTTP method
		{
			name:           "POST method not allowed",
			method:         "POST",
			queryParam:     "Alice",
			expectedStatus: http.StatusMethodNotAllowed,
			expectedError:  "Method not allowed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create request
			url := "/hello-world"
			if tt.queryParam != "" {
				url += "?name=" + tt.queryParam
			}

			req := httptest.NewRequest(tt.method, url, nil)
			w := httptest.NewRecorder()

			// Call handler
			HelloHandler(w, req)

			// Check status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// Check content type
			expectedContentType := "application/json"
			if contentType := w.Header().Get("Content-Type"); contentType != expectedContentType {
				t.Errorf("Expected Content-Type %s, got %s", expectedContentType, contentType)
			}

			// Parse response body
			var response Response
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("Failed to parse response JSON: %v", err)
			}

			// Check expected message or error
			if tt.expectedMsg != "" {
				if response.Message != tt.expectedMsg {
					t.Errorf("Expected message %q, got %q", tt.expectedMsg, response.Message)
				}
				if response.Error != "" {
					t.Errorf("Expected no error, got %q", response.Error)
				}
			}

			if tt.expectedError != "" {
				if response.Error != tt.expectedError {
					t.Errorf("Expected error %q, got %q", tt.expectedError, response.Error)
				}
				if response.Message != "" {
					t.Errorf("Expected no message, got %q", response.Message)
				}
			}
		})
	}
}

func TestHelperFunctions(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/test", nil)

	// Test writeJSON
	writeJSON(req.Context(), w, http.StatusOK, Response{Message: "Success"})
	if w.Code != http.StatusOK {
		t.Errorf("writeJSON: Expected status %d, got %d", http.StatusOK, w.Code)
	}
	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("writeJSON: Expected Content-Type application/json")
	}

	// Test writeError
	w = httptest.NewRecorder()
	writeError(req.Context(), w, http.StatusBadRequest, "Test error")
	if w.Code != http.StatusBadRequest {
		t.Errorf("writeError: Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
	var response Response
	json.Unmarshal(w.Body.Bytes(), &response)
	if response.Error != "Test error" {
		t.Errorf("writeError: Expected error %q, got %q", "Test error", response.Error)
	}
}
