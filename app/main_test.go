package main

import (
	"context"
	"errors"
	"strings"
	"net/http"
	"net/http/httptest"
	"testing"
)

type mockUsersStore struct {
	users []User
	err   error
}

func (m mockUsersStore) ListUsers(_ context.Context) ([]User, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.users, nil
}

func TestBuildHandlerHealthz(t *testing.T) {
	h := buildHandler(serverConfig{CORSAllowOrigin: "https://example.com"}, mockUsersStore{})
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusOK)
	}
	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "https://example.com" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, "https://example.com")
	}
	if got := rr.Header().Get("X-Request-ID"); got == "" {
		t.Fatal("X-Request-ID header is empty")
	}
}

func TestBuildHandlerOptionsPreflight(t *testing.T) {
	h := buildHandler(serverConfig{CORSAllowOrigin: "*"}, mockUsersStore{})
	req := httptest.NewRequest(http.MethodOptions, "/users", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusOK)
	}
}

func TestBuildHandlerUsersSuccessWithoutDB(t *testing.T) {
	h := buildHandler(serverConfig{CORSAllowOrigin: "*"}, mockUsersStore{
		users: []User{
			{ID: 1, Name: "Alice", Email: "alice@example.com"},
			{ID: 2, Name: "Bob", Email: "bob@example.com"},
		},
	})
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusOK)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "alice@example.com") || !strings.Contains(body, "bob@example.com") {
		t.Fatalf("unexpected body: %s", body)
	}
}

func TestBuildHandlerUsersStoreError(t *testing.T) {
	h := buildHandler(serverConfig{CORSAllowOrigin: "*"}, mockUsersStore{err: errors.New("store failure")})
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rr.Code, http.StatusInternalServerError)
	}
}
