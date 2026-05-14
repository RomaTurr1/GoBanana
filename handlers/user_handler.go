package handlers

import (
    "net/http"

    "go-rubezh/database"
    "go-rubezh/models"

    "github.com/gin-gonic/gin"
)

func Ping(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "message": "server is working",
    })
}

func GetUsers(c *gin.Context) {
    rows, err := database.DB.Query("SELECT id, name, email FROM users")
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    defer rows.Close()

    users := []models.User{}

    for rows.Next() {
        var user models.User
        rows.Scan(&user.ID, &user.Name, &user.Email)
        users = append(users, user)
    }

    c.JSON(http.StatusOK, users)
}
