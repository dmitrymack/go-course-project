package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClient(t *testing.T) {
	c := NewClient("http://localhost:8080/")

	if c.baseURL != "http://localhost:8080" {
		t.Fatalf("expected trimmed url, got %q", c.baseURL)
	}

	if c.client == nil {
		t.Fatal("http client is nil")
	}
}

func TestGetOrderOK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/orders/123" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}

		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{
			"order":"123",
			"status":"PROCESSED",
			"accrual":500
		}`))
	}))
	defer server.Close()

	client := NewClient(server.URL)

	order, err := client.GetOrder(context.Background(), "123")
	if err != nil {
		t.Fatal(err)
	}

	if order.Order != "123" {
		t.Fatal(order.Order)
	}

	if order.Status != "PROCESSED" {
		t.Fatal(order.Status)
	}

	if order.Accrual == nil || *order.Accrual != 500 {
		t.Fatal(order.Accrual)
	}
}

func TestGetOrder204(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewClient(server.URL)

	_, err := client.GetOrder(context.Background(), "123")

	if err != ErrOrderNotRegistered {
		t.Fatalf("expected ErrOrderNotRegistered got %v", err)
	}
}

func TestGetOrder429(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer server.Close()

	client := NewClient(server.URL)

	_, err := client.GetOrder(context.Background(), "123")

	if err != ErrTooManyRequests {
		t.Fatalf("expected ErrTooManyRequests got %v", err)
	}
}

func TestGetOrder500(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient(server.URL)

	_, err := client.GetOrder(context.Background(), "123")

	if err == nil {
		t.Fatal("expected error")
	}
}

func TestGetOrderInvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("{"))
	}))
	defer server.Close()

	client := NewClient(server.URL)

	_, err := client.GetOrder(context.Background(), "123")

	if err == nil {
		t.Fatal("expected json error")
	}
}
