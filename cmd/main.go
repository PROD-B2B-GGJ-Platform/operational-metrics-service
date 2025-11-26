package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()
	
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "UP", "service": "operational-metrics-service"})
	})
	
	r.GET("/metrics", func(c *gin.Context) {
		c.JSON(200, gin.H{"cpu_usage": 45.2, "memory_usage": 60.5})
	})
	
	r.Run(":8108")
}

