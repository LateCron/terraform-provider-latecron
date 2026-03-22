package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestClient(server *httptest.Server) *Client {
	return &Client{
		BaseURL:    server.URL,
		APIKey:     "cp_live_test_key",
		HTTPClient: server.Client(),
		UserAgent:  "terraform-provider-latecron/test",
	}
}

func TestCreateMonitor(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/api/crons" {
			t.Errorf("expected /api/crons, got %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer cp_live_test_key" {
			t.Error("missing or wrong auth header")
		}

		var input CreateMonitorInput
		json.NewDecoder(r.Body).Decode(&input)
		if input.Name != "test-monitor" {
			t.Errorf("expected name test-monitor, got %s", input.Name)
		}
		if input.IntervalSeconds != 3600 {
			t.Errorf("expected interval 3600, got %d", input.IntervalSeconds)
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(CreateMonitorResponse{
			Monitor: Monitor{
				ID:              "test-id-123",
				Name:            "test-monitor",
				Slug:            "abc123",
				Type:            "passive",
				Status:          "new",
				IntervalSeconds: 3600,
				GraceSeconds:    900,
				Tags:            []string{},
				AssignedTo:      []string{},
				TargetMethod:    "GET",
				RetryEnabled:    true,
				CreatedAt:       "2024-01-01T00:00:00Z",
				UpdatedAt:       "2024-01-01T00:00:00Z",
			},
			PingURL: "https://latecron.dev/cron/abc123/ping",
		})
	}))
	defer server.Close()

	client := newTestClient(server)
	monitor, pingURL, err := client.CreateMonitor(context.Background(), CreateMonitorInput{
		Name:            "test-monitor",
		Type:            "passive",
		IntervalSeconds: 3600,
		GraceSeconds:    900,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if monitor.ID != "test-id-123" {
		t.Errorf("expected ID test-id-123, got %s", monitor.ID)
	}
	if monitor.Slug != "abc123" {
		t.Errorf("expected slug abc123, got %s", monitor.Slug)
	}
	if pingURL != "https://latecron.dev/cron/abc123/ping" {
		t.Errorf("expected ping URL https://latecron.dev/cron/abc123/ping, got %s", pingURL)
	}
}

func TestGetMonitor_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Cron not found"})
	}))
	defer server.Close()

	client := newTestClient(server)
	monitor, err := client.GetMonitor(context.Background(), "nonexistent-id")
	if err != nil {
		t.Fatalf("expected no error on 404, got: %v", err)
	}
	if monitor != nil {
		t.Error("expected nil monitor on 404")
	}
}

func TestDeleteMonitor(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("expected DELETE, got %s", r.Method)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := newTestClient(server)
	err := client.DeleteMonitor(context.Background(), "test-id")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestListMonitors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("status") != "down" {
			t.Errorf("expected status=down query param, got %s", r.URL.Query().Get("status"))
		}
		json.NewEncoder(w).Encode(ListMonitorsResponse{
			Monitors: []Monitor{
				{
					ID:              "m1",
					Name:            "monitor-1",
					Status:          "down",
					Type:            "passive",
					IntervalSeconds: 60,
					GraceSeconds:    0,
					TargetMethod:    "GET",
					RetryEnabled:    true,
					Tags:            []string{},
					AssignedTo:      []string{},
					Slug:            "abc",
					CreatedAt:       "2024-01-01T00:00:00Z",
					UpdatedAt:       "2024-01-01T00:00:00Z",
				},
			},
		})
	}))
	defer server.Close()

	client := newTestClient(server)
	monitors, err := client.ListMonitors(context.Background(), "down")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(monitors) != 1 {
		t.Fatalf("expected 1 monitor, got %d", len(monitors))
	}
	if monitors[0].Name != "monitor-1" {
		t.Errorf("expected name monitor-1, got %s", monitors[0].Name)
	}
}

func TestRetryOn429(t *testing.T) {
	attempts := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts <= 2 {
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte(`{"error":"Rate limited"}`))
			return
		}
		json.NewEncoder(w).Encode(ListMonitorsResponse{
			Monitors: []Monitor{},
		})
	}))
	defer server.Close()

	client := newTestClient(server)
	_, err := client.ListMonitors(context.Background(), "")
	if err != nil {
		t.Fatalf("expected success after retries, got: %v", err)
	}
	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
}
