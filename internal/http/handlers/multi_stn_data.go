package handlers

import (
	"github.com/bortiz-101/go-acis/internal/acis"
	"github.com/gin-gonic/gin"
)

func MultiStnData(client *acis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload acis.MultiStnDataRequest

		if !bindJSON(c, &payload) {
			return
		}

		result, err := client.GetMultiStnData(c.Request.Context(), payload)
		respondJSON(c, result, err)
	}
}
