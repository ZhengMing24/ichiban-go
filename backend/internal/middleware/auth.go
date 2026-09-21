package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"ichibango-backend/internal/response"
)

var (
	ErrNotLoggedIn    = errors.New("not logged in")
	ErrInvalidSession = errors.New("invalid session")
)

// UserIDFromCookie returns the user ID from the access_token cookie.
func UserIDFromCookie(c *gin.Context, secret []byte) (string, error) {
	tokenStr, err := c.Cookie("access_token")
	if err != nil || tokenStr == "" {
		return "", ErrNotLoggedIn
	}

	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil || !token.Valid {
		return "", ErrInvalidSession
	}
	return claims.Subject, nil
}

func AuthRequired(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := UserIDFromCookie(c, secret)
		if err != nil {
			response.AbortError(c, http.StatusUnauthorized, err.Error())
			return
		}

		c.Set("userID", userID)
		c.Next()
	}
}
