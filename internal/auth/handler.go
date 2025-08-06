package auth

import (
	"go-auth/internal/database"
	"go-auth/models"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func SignUp(db *database.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required,min=6"`
		}

		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
			return
		}

		user := &models.User{
			Email:    body.Email,
			Password: string(hashedPassword),
			Role:     "visitor",
		}

		if err := db.CreateUser(user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "User already exists"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": "User created successfully"})
	}
}

func Login(db *database.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		// get the email pass of req body
		var body struct {
			Email    string `json:"email" binding:"required,email"`
			Password string `json:"password" binding:"required,min=6"`
		}

		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// look up registered user
		user, err := db.FindUserByEmail(body.Email)
		if user.ID == 0 || err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "user does not exist"})
			return
		}

		// compare the password with the registered one
		err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(body.Password))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid password"})
			return
		}

		// generate jwt token
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": user.ID,
			"exp": time.Now().Add(time.Hour * 24 * 30).Unix(),
		})

		secret := os.Getenv("HMAC_SECRET")
		// Sign and get the complete encoded token as a string using the secret
		tokenString, err := token.SignedString([]byte(secret))
		fmt.Println("lma2o", tokenString)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "failed to create token"})
			return
		}

		// send it back
		// use cookie instead
		c.SetSameSite(http.SameSiteLaxMode)
		// TODO: for the 'secure' make it true for prod?
		isProd := false
		if os.Getenv("APP_ENV") == "prod" {
			isProd = true
		}
		// send the token in cookie
		c.SetCookie("Authorization", tokenString, 3600*24*30, "", "", isProd, true)
		c.JSON(http.StatusOK, gin.H{
			"token": tokenString,
		})
	}
}

func Validate(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "logged in",
	})
}
