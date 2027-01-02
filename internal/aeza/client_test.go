package aeza

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewClientValidation(t *testing.T) {
	if _, err := NewClient("https://example.test/api", "", time.Second); err == nil {
		t.Fatal("expected missing API key error")
	}
	if _, err := NewClient("not a URL", "key", time.Second); err == nil {
		t.Fatal("expected invalid URL error")
	}
}

func TestListIPv4UsesV2AndAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v2/services/42/networks/ipv4" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if r.Header.Get("X-API-KEY") != "secret" {
			t.Fatalf("missing API key")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"total":1,"items":[{"key":"ip-1","value":"203.0.113.10","gateway":"203.0.113.1","mask":"255.255.255.0","domain":"example.invalid"}]}`))
	}))
	defer server.Close()

	client, err := NewClient(server.URL+"/api", "secret", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	got, err := client.ListIPv4(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Items) != 1 || got.Items[0].Value != "203.0.113.10" {
		t.Fatalf("unexpected IPv4 response: %+v", got)
	}
}

func TestResolveCreatedServicePollsUntilVisible(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/services/42") && calls < 2 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.URL.Path == "/api/v2/services" {
			if calls < 2 {
				_, _ = w.Write([]byte(`{"items":[],"total":0}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"id":42,"name":"node","productId":1,"status":"active"}],"total":1}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":42,"name":"node","productId":1,"status":"active"}`))
	}))
	defer server.Close()
	client, err := NewClient(server.URL+"/api", "secret", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	service, err := client.ResolveCreatedService(context.Background(), 42, "node", 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if service.ID != 42 {
		t.Fatalf("id = %d", service.ID)
	}
}

func TestDeleteIPv4SendsNumericKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Fatalf("method = %s", r.Method)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["key"] != float64(123) {
			t.Fatalf("key = %#v, want numeric 123", body["key"])
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := NewClient(server.URL+"/api", "secret", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.DeleteIPv4(context.Background(), 42, "123"); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteIPv4RejectsNonNumericKey(t *testing.T) {
	client, err := NewClient("https://example.test/api", "secret", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if err := client.DeleteIPv4(context.Background(), 42, "ip-1"); err == nil {
		t.Fatal("expected non-numeric IPv4 key error")
	}
}

func TestGetRetriesTransientFailures(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":42,"name":"node"}`))
	}))
	defer server.Close()

	client, err := NewClient(server.URL+"/api", "secret", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	service, err := client.GetService(context.Background(), 42)
	if err != nil {
		t.Fatal(err)
	}
	if service.ID != 42 || calls.Load() != 3 {
		t.Fatalf("service=%+v calls=%d", service, calls.Load())
	}
}

func TestNotFoundResponsePreservesStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"missing"}`))
	}))
	defer server.Close()

	client, err := NewClient(server.URL+"/api", "secret", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.GetService(context.Background(), 42)
	if !IsNotFound(err) {
		t.Fatalf("error = %v, want not-found API error", err)
	}
}

func TestListServicesPaginates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("offset") {
		case "0":
			_, _ = w.Write([]byte(`{"items":[{"id":1,"name":"one"}],"total":2}`))
		case "1000":
			_, _ = w.Write([]byte(`{"items":[{"id":2,"name":"two"}],"total":2}`))
		default:
			t.Fatalf("unexpected offset %q", r.URL.Query().Get("offset"))
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL+"/api", "secret", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	services, err := client.ListServices(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if services.Total != 2 || len(services.Items) != 2 {
		t.Fatalf("services=%+v", services)
	}
}

func TestListServicesStopsOnShortPageWithoutTotal(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"id":1,"name":"one"}]}`))
	}))
	defer server.Close()

	client, err := NewClient(server.URL+"/api", "secret", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	services, err := client.ListServices(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 1 || len(services.Items) != 1 {
		t.Fatalf("calls=%d services=%+v", calls.Load(), services)
	}
}
