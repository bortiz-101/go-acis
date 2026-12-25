package handlers

import (
	"github.com/bortiz-101/go-acis/internal/acis"
	"github.com/gin-gonic/gin"
)

func GeneralData(client *acis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload acis.GeneralRequest

		if !bindJSON(c, &payload) {
			return
		}

		result, err := client.GetGeneralData(c.Request.Context(), payload)
		respondJSON(c, result, err)
	}
}
