package handlers

import (
	"net/http"

	"github.com/bortiz-101/go-acis/internal/acis"
	"github.com/gin-gonic/gin"
)

// same handler pattern across all endpoints
func StnMeta(client *acis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var payload acis.StnMetaRequest

		if err := c.ShouldBindJSON(&payload); err != nil {
			c.JSON(http.StatusBadRequest, acis.Error{
				Message: "Invalid JSON payload",
				Code:    "INVALID_JSON",
			})
			return
		}

		result, err := client.GetStnMeta(c.Request.Context(), payload)
		if err != nil {
			c.JSON(http.StatusBadGateway, acis.Error{
				Message: err.Error(),
				Code:    "ACIS_ERROR",
			})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}
