package service

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/dmitrymack/go-course-project.git/internal/model"
	storage "github.com/dmitrymack/go-course-project.git/internal/storage/DB"
	"golang.org/x/crypto/bcrypt"
)

func TestJWT(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")

	token, err := BuildJWTString(42)
	if err != nil {
		t.Fatal(err)
	}

	id := GetUserID(token)

	if id != 42 {
		t.Fatalf("expected 42 got %d", id)
	}
}

func TestJWTInvalid(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")

	id := GetUserID("invalid token")

	if id != 0 {
		t.Fatalf("expected 0 got %d", id)
	}
}

func TestJWTEmpty(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret")

	id := GetUserID("")

	if id != 0 {
		t.Fatalf("expected 0 got %d", id)
	}
}

func TestRegisterUser(t *testing.T) {

	mock := &MockStorage{
		CreateUserFn: func(ctx context.Context, login string, hash []byte) (model.User, error) {

			if login != "admin" {
				t.Fatal("wrong login")
			}

			if bcrypt.CompareHashAndPassword(hash, []byte("123456")) != nil {
				t.Fatal("password wasn't hashed")
			}

			return model.User{
				ID:    1,
				Login: login,
			}, nil
		},
	}

	s := &GeneralService{db: mock}

	_, err := s.RegisterUser(context.Background(), "admin", "123456")
	if err != nil {
		t.Fatal(err)
	}
}

func TestRegisterUserExists(t *testing.T) {

	mock := &MockStorage{
		CreateUserFn: func(ctx context.Context, login string, hash []byte) (model.User, error) {
			return model.User{}, storage.ErrLoginExist
		},
	}

	s := &GeneralService{db: mock}

	_, err := s.RegisterUser(context.Background(), "admin", "123456")

	if !errors.Is(err, storage.ErrLoginExist) {
		t.Fatal(err)
	}
}

func TestLoginUser(t *testing.T) {

	hash, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)

	mock := &MockStorage{
		GetUserByLoginFn: func(ctx context.Context, login string) (model.User, error) {
			return model.User{
				ID:           10,
				Login:        login,
				PasswordHash: hash,
			}, nil
		},
	}

	s := &GeneralService{db: mock}

	token, err := s.LoginUser(context.Background(), "admin", "123456")
	if err != nil {
		t.Fatal(err)
	}

	if token == "" {
		t.Fatal("expected token")
	}

	userID := GetUserID(token)
	if userID != 10 {
		t.Fatalf("expected userID=10, got %d", userID)
	}
}

func TestLoginWrongPassword(t *testing.T) {

	hash, _ := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)

	mock := &MockStorage{
		GetUserByLoginFn: func(ctx context.Context, login string) (model.User, error) {
			return model.User{
				ID:           10,
				Login:        login,
				PasswordHash: hash,
			}, nil
		},
	}

	s := &GeneralService{db: mock}

	_, err := s.LoginUser(context.Background(), "admin", "654321")

	if !errors.Is(err, storage.ErrBadCredentials) {
		t.Fatalf("expected ErrBadCredentials, got %v", err)
	}
}
