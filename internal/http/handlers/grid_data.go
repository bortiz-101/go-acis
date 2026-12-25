package handlers

import (
	"github.com/bortiz-101/go-acis/internal/acis"
	"github.com/gin-gonic/gin"
)

func GridData(client *acis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload acis.GridRequest

		if !bindJSON(c, &payload) {
			return
		}

		result, err := client.GetGridData(c.Request.Context(), payload)
		respondJSON(c, result, err)
	}
}
