package main

import (
	"github.com/gin-gonic/gin"
	"gin/routes"
)

func main() {
	r := gin.Default()

	//Routes entry points
	routes.RegisterRoutes(r)

	r.Run(":8080")
}
