package server

import (
	"go-auth/internal/auth"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func (s *Server) HelloWorldHandler(c *gin.Context) {
	resp := make(map[string]string)
	resp["message"] = "Hello World!"
	c.JSON(http.StatusOK, resp)
}

func (s *Server) setupMiddlewares() {
	s.router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Authorization", "Content-Type"},
		AllowCredentials: true,
	}))
}

func (s *Server) registerRoutes() {
	s.router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Hello World"})
	})

	authGroup := s.router.Group("/auth")
	{
		authGroup.POST("/signup", auth.SignUp(s.db))
		authGroup.POST("/login", auth.Login(s.db))
		authGroup.POST("/logout", auth.Logout)
		authGroup.POST("/refresh", auth.RefreshAccessToken(s.db))
	}

	s.router.GET("/validate",
		auth.AuthenticateUser(s.db),
		func(c *gin.Context) {
			u, _ := c.Get("user")
			c.JSON(http.StatusOK, gin.H{
				"message": u,
			})
		},
	)

	s.router.GET("/buckets",
		auth.AuthenticateUser(s.db),
		func(c *gin.Context) {
			s.bucket.ListObjects()
			buckets, err := s.bucket.ListBuckets()
			if err != nil {
				c.JSON(http.StatusFailedDependency, gin.H{
					"message": err,
				})
				return
			}
			c.JSON(http.StatusOK, gin.H{
				"message": buckets,
			})
		},
	)

	// other routes
}
