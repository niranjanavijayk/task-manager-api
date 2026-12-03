package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
)

// RequestLogger is our custom middleware.
// It prints the HTTP method and URL of every incoming request,
// then passes control on to the next handler with c.Next().
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Printf("[REQUEST] %s %s", c.Request.Method, c.Request.URL.String())
		c.Next()
	}
}
