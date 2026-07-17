package handler

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
)

func TestRegister(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		serviceErr error
		wantStatus int
		wantCookie bool
	}{
		{
			name:       "success",
			body:       `{"login":"admin","password":"123456"}`,
			wantStatus: http.StatusOK,
			wantCookie: true,
		},
		{
			name:       "bad json",
			body:       `{`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty login",
			body:       `{"login":"","password":"123456"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "login exists",
			body:       `{"login":"admin","password":"123456"}`,
			serviceErr: storage.ErrLoginExist,
			wantStatus: http.StatusConflict,
		},
		{
			name:       "internal error",
			body:       `{"login":"admin","password":"123456"}`,
			serviceErr: errors.New("db error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			mock := &mockService{
				registerUserFn: func(ctx context.Context, login, password string) (string, error) {
					return "token", tt.serviceErr
				},
			}

			h := &Handler{
				service: mock,
			}

			req := httptest.NewRequest(http.MethodPost, "/api/user/register", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()

			h.Register(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected %d got %d", tt.wantStatus, rec.Code)
			}

			if tt.wantCookie {
				if len(rec.Result().Cookies()) != 1 {
					t.Fatal("cookie wasn't set")
				}
			}
		})
	}
}

func TestLogin(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		serviceErr error
		wantStatus int
		wantCookie bool
	}{
		{
			name:       "success",
			body:       `{"login":"admin","password":"123456"}`,
			wantStatus: http.StatusOK,
			wantCookie: true,
		},
		{
			name:       "bad json",
			body:       `{`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "bad credentials",
			body:       `{"login":"admin","password":"123456"}`,
			serviceErr: storage.ErrBadCredentials,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "internal error",
			body:       `{"login":"admin","password":"123456"}`,
			serviceErr: errors.New("db error"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			mock := &mockService{
				loginUserFn: func(ctx context.Context, login, password string) (string, error) {
					return "token", tt.serviceErr
				},
			}

			h := &Handler{
				service: mock,
			}

			req := httptest.NewRequest(http.MethodPost, "/api/user/login", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()

			h.Login(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected %d got %d", tt.wantStatus, rec.Code)
			}

			if tt.wantCookie {
				if len(rec.Result().Cookies()) != 1 {
					t.Fatal("cookie wasn't set")
				}
			}
		})
	}
}

func TestAuthorize(t *testing.T) {
	h := &Handler{}

	rec := httptest.NewRecorder()

	h.authorize(rec, "my-token")

	resp := rec.Result()

	if len(resp.Cookies()) != 1 {
		t.Fatal("cookie not found")
	}

	cookie := resp.Cookies()[0]

	if cookie.Value != "my-token" {
		t.Fatal("wrong cookie value")
	}

	if !cookie.HttpOnly {
		t.Fatal("cookie should be HttpOnly")
	}
}
