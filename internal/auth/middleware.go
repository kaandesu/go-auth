package auth

import (
	"go-auth/internal/database"
	"go-auth/internal/response"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthClaims struct {
	jwt.RegisteredClaims
}

func abort(c *gin.Context, msg string) {
	response.Respond(c, http.StatusUnauthorized, msg, nil)
	c.Abort()
}

func AuthenticateUser(db *database.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, err := c.Cookie("Authorization")
		if err != nil {
			abort(c, "Authorization cookie missing")
			return
		}

		claims := &AuthClaims{}

		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(os.Getenv("HMAC_SECRET")), nil
		})

		if err != nil || !token.Valid {
			abort(c, "Invalid token: "+err.Error())
			return
		}

		if claims.ExpiresAt == nil || claims.ExpiresAt.Time.Before(time.Now()) {
			abort(c, "Token expired")
			return
		}

		if claims.Subject == "" {
			abort(c, "Missing sub claim")
			return
		}

		user, err := db.FindUserById(claims.Subject)
		if err != nil || user.ID == 0 {
			abort(c, "User not found")
			return
		}

		c.Set("user", user)
		c.Next()
	}
}
