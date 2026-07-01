package service

import (
	"context"
	"fmt"
	"os"

	"github.com/dmitrymack/go-course-project.git/internal/storage"
	"github.com/golang-jwt/jwt/v4"
	_ "github.com/joho/godotenv/autoload"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	db *storage.Postgres
}

type Claims struct {
	jwt.RegisteredClaims
	UserID int64
}

func NewAuthService(postgres *storage.Postgres) *AuthService {
	return &AuthService{
		db: postgres,
	}
}

func (a *AuthService) RegisterUser(ctx context.Context, login string, password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	user, err := a.db.CreateUser(ctx, login, hash)
	if err != nil {
		return "", err
	}

	token, err := BuildJWTString(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (a *AuthService) LoginUser(ctx context.Context, login string, password string) (string, error) {
	user, err := a.db.GetUserByLogin(ctx, login)
	if err != nil {
		return "", err
	}

	if err = bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)); err != nil {
		return "", storage.ErrBadCredentials
	}

	token, err := BuildJWTString(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}

func BuildJWTString(userID int64) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		RegisteredClaims: jwt.RegisteredClaims{},
		UserID:           userID,
	})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func GetUserID(tokenString string) int64 {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims,
		func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		})
	if err != nil {
		return 0
	}

	if !token.Valid {
		return 0
	}

	return claims.UserID
}
