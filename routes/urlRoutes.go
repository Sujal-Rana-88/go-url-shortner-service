package routes

import (
	"github.com/gin-gonic/gin"
	"go-url-shortner/controllers" 
)

func RegisterUrlRoutes(router *gin.Engine) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Health is Good"})
	})

	router.POST("/url", controllers.CreateShortUrl)
	router.GET("/url/:url", controllers.GetOriginalUrl)
}
