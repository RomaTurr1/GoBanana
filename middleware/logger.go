package middleware

import (
    "fmt"
    "time"

    "github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()

        c.Next()

        fmt.Println("Method:", c.Request.Method)
        fmt.Println("Path:", c.Request.URL.Path)
        fmt.Println("Status:", c.Writer.Status())
        fmt.Println("Time:", time.Since(start))
    }
}
