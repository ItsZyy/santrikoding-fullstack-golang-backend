package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		
		c.JSON(200, gin.H{
			"message": "Hello, Hacker Ezy",
		})
	})

	router.Run(":3000")
}