package handlers

import (
	"github.com/bortiz-101/go-acis/internal/acis"
	"github.com/gin-gonic/gin"
)

// same handler pattern across all endpoints
func StnMeta(client *acis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload acis.StnMetaRequest

		if !bindJSON(c, &payload) {
			return
		}

		result, err := client.GetStnMeta(c.Request.Context(), payload)
		respondJSON(c, result, err)
	}
}
