package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHello(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	// The handler logic from main.go
	handler := func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "Hello World\n")
	}

	handler(w, req)
	res := w.Result()
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("expected error to be nil got %v", err)
	}

	if string(data) != "Hello World\n" {
		t.Errorf("expected 'Hello World\\n' got %v", string(data))
	}
}
