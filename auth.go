package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func BasicAuthMiddleware(user, pass string) gin.HandlerFunc {
	return gin.BasicAuth(gin.Accounts{ 
		user: pass, // map
	})
}

func HealthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
