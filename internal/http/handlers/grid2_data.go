package handlers

import (
	"github.com/bortiz-101/go-acis/internal/acis"
	"github.com/gin-gonic/gin"
)

func Grid2Data(client *acis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload acis.Grid2Request

		if !bindJSON(c, &payload) {
			return
		}

		result, err := client.GetGrid2Data(c.Request.Context(), payload)
		respondJSON(c, result, err)
	}
}
