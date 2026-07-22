package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dmitrymack/go-course-project.git/internal/contextKeys"
	"github.com/dmitrymack/go-course-project.git/internal/service"
)

func TestAuthorizerHandler_NoCookie(t *testing.T) {
	called := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	AuthorizerHandler(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected %d got %d", http.StatusUnauthorized, rec.Code)
	}

	if called {
		t.Fatal("next handler should not be called")
	}
}

func TestAuthorizerHandler_InvalidToken(t *testing.T) {
	called := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{
		Name:  "userToken",
		Value: "invalid-token",
	})

	rec := httptest.NewRecorder()

	AuthorizerHandler(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected %d got %d", http.StatusUnauthorized, rec.Code)
	}

	if called {
		t.Fatal("next handler should not be called")
	}
}

func TestAuthorizerHandler_OK(t *testing.T) {
	token, err := service.BuildJWTString(42)
	if err != nil {
		t.Fatal(err)
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		userID, ok := r.Context().Value(contextKeys.UserIDContextKey).(int64)
		if !ok {
			t.Fatal("userID not found in context")
		}

		if userID != 42 {
			t.Fatalf("expected 42 got %d", userID)
		}

		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{
		Name:  "userToken",
		Value: token,
	})

	rec := httptest.NewRecorder()

	AuthorizerHandler(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rec.Code)
	}
}
