package routes

import (
    "go-rubezh/handlers"
    "go-rubezh/middleware"

    "github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
    router.Use(middleware.Logger())

    router.GET("/ping", handlers.Ping)
    router.GET("/users", handlers.GetUsers)
}
