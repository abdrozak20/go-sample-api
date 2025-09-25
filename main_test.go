package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func decodeResponse(recorder *httptest.ResponseRecorder) (Message, error) {
	var msg Message
	err := json.Unmarshal(recorder.Body.Bytes(), &msg)
	return msg, err
}

func TestHomeHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	homeHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	msg, err := decodeResponse(rec)
	if err != nil {
		t.Fatal("failed to decode response:", err)
	}

	expected := "Hello bro, Go API is running nih"
	if msg.Message != expected {
		t.Errorf("expected message %q, got %q", expected, msg.Message)
	}
}
