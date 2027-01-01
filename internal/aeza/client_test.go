package aeza

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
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
