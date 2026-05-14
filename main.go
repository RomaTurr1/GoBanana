package main

import (
    "go-rubezh/database"
    "go-rubezh/routes"

    "github.com/gin-gonic/gin"
)

func main() {
    database.ConnectDB()
    database.CreateUsersTable()
    database.InsertTestUsers()

    router := gin.Default()
    routes.SetupRoutes(router)

    router.Run(":8080")
}
