package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetMarketEnv(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"current": gin.H{
				"id":          "interest_rate_up",
				"label":       "Interest Rate Up",
				"layer":       1,
				"description": "High debt companies lose HP every turn",
				"effects": []gin.H{
					{
						"target":    "high_debt",
						"type":      "hp_drain_per_turn",
						"value":     0.05,
						"condition": "debt_ratio > 0.5",
					},
				},
			},
		},
	})
}
