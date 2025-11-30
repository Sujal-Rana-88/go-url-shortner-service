package main

import (
	"github.com/gin-gonic/gin"
	"go-url-shortner/routes" 
)

func main() {
	router := gin.Default()

	routes.RegisterUrlRoutes(router)

	router.Run(":3000")
}
