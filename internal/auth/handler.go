package auth

import (
	"go-auth/internal/database"
	"go-auth/internal/response"
	"go-auth/models"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	ErrUserExists      = "User already exists"
	ErrUserNotFound    = "User does not exist"
	ErrInvalidPassword = "Invalid password"
	ErrTokenFailure    = "Failed to create token"
)

func SignUp(db *database.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required,min=6"`
		}

		if err := c.ShouldBindJSON(&body); err != nil {
			response.Respond(c, http.StatusBadRequest, err.Error(), nil)
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
		if err != nil {
			response.Respond(c, http.StatusInternalServerError, ErrTokenFailure, nil)
			return
		}

		user := &models.User{
			Email:    body.Email,
			Password: string(hashedPassword),
			Role:     "visitor",
		}

		if err := db.CreateUser(user); err != nil {
			response.Respond(c, http.StatusConflict, ErrUserExists, nil)
			return
		}

		response.Respond(c, http.StatusCreated, "User created successfully", nil)
	}
}

func Login(db *database.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required,min=6"`
		}

		if err := c.ShouldBindJSON(&body); err != nil {
			response.Respond(c, http.StatusBadRequest, err.Error(), nil)
			return
		}

		user, err := db.FindUserByEmail(body.Email)
		if err != nil {
			response.Respond(c, http.StatusInternalServerError, "Something went wrong", nil)
			return
		}
		if user.ID == 0 {
			response.Respond(c, http.StatusUnauthorized, ErrUserNotFound, nil)
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password))
		if err != nil {
			response.Respond(c, http.StatusUnauthorized, ErrInvalidPassword, nil)
			return
		}

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": user.ID,
			"exp": time.Now().Add(time.Hour * 24 * 30).Unix(),
		})

		secret := os.Getenv("HMAC_SECRET")
		tokenString, err := token.SignedString([]byte(secret))
		if err != nil {
			response.Respond(c, http.StatusBadRequest, ErrTokenFailure, nil)
			return
		}

		c.SetSameSite(http.SameSiteLaxMode)
		isProd := os.Getenv("APP_ENV") == "prod"
		c.SetCookie("Authorization", tokenString, 3600*24*30, "/", "", isProd, true)

		response.Respond(c, http.StatusOK, "Login successful", gin.H{"token": tokenString})
	}
}

func Logout(c *gin.Context) {
	c.SetCookie("Authorization", "", -1, "/", "", false, true)
	response.Respond(c, http.StatusOK, "Logged out successfully", nil)
}

func Validate(c *gin.Context) {
	response.Respond(c, http.StatusOK, "Logged in", nil)
}
