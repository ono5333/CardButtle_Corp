package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetCards(c *gin.Context) {
	cardsMu.RLock()
	defer cardsMu.RUnlock()

	list := make([]any, 0, len(cards))
	for _, card := range cards {
		list = append(list, card)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"cards":  list,
			"total":  len(list),
			"limit":  len(list),
			"offset": 0,
		},
	})
}

func GetCard(c *gin.Context) {
	id := c.Param("id")

	cardsMu.RLock()
	card, ok := cards[id]
	cardsMu.RUnlock()
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error": gin.H{
				"code":    "CARD_NOT_FOUND",
				"message": "card not found",
				"details": gin.H{"id": id},
			},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"card": card,
		},
	})
}
