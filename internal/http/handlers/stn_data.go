package handlers

import (
	"github.com/bortiz-101/go-acis/internal/acis"
	"github.com/gin-gonic/gin"
)

func StnData(client *acis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload acis.StnDataRequest

		if !bindJSON(c, &payload) {
			return
		}

		result, err := client.GetStnData(c.Request.Context(), payload)
		respondJSON(c, result, err)
	}
}
