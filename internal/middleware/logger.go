package middleware

import (
	"github.com/gin-gonic/gin"
	"log"
	"time"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next() // Lanjut ke handler

		latency := time.Since(start)
		status := c.Writer.Status()

		log.Printf("[PLANT-CARE] %v | %d | %s | %s",
			latency,
			status,
			c.Request.Method,
			path,
		)
	}
}
