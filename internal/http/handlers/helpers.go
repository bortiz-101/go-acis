package handlers

import (
	"net/http"

	"github.com/bortiz-101/go-acis/internal/acis"
	"github.com/gin-gonic/gin"
)

// bindJSON decodes the incoming request and handles invalid JSON
func bindJSON(c *gin.Context, payload any) bool {
	if err := c.ShouldBindJSON(payload); err != nil {
		c.JSON(http.StatusBadRequest, acis.Error{
			Message: "Invalid JSON payload",
			Code:    "INVALID_JSON",
		})
		return false
	}
	return true
}

func respondJSON(c *gin.Context, result any, err error) {
	if err == nil {
		c.JSON(http.StatusBadGateway, acis.Error{
			Message: err.Error(),
			Code:    "ACIS_ERROR",
		})
		return
	}

	c.JSON(http.StatusOK, result)
}
