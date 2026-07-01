package middleware

import (
	"context"
	"net/http"

	"github.com/dmitrymack/go-course-project.git/internal/contextKeys"
	"github.com/dmitrymack/go-course-project.git/internal/service"
)

func AuthorizerHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(string(contextKeys.UserTokenCookieName))
		if err != nil {
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			return
		}

		userID := service.GetUserID(cookie.Value)
		if userID == 0 {
			http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), contextKeys.UserIDContextKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
