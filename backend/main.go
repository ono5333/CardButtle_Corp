package main

import (
	"net/http"

	"marketlegends/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.Use(corsMiddleware())

	v1 := r.Group("/api/v1")
	{
		v1.GET("/cards", handlers.GetCards)
		v1.GET("/cards/:id", handlers.GetCard)
		v1.GET("/market-env", handlers.GetMarketEnv)
		v1.POST("/battle/start", handlers.StartBattle)
		v1.POST("/battle/action", handlers.BattleAction)
		v1.GET("/battle/:id", handlers.GetBattle)
	}

	_ = r.Run(":8080")
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
