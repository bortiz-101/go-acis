package apihttp

import (
	"github.com/bortiz-101/go-acis/internal/acis"
	"github.com/bortiz-101/go-acis/internal/http/handlers"
	"github.com/gin-gonic/gin"
)

// router now needs ACIS client to be created
func CreateRouter(acisClient *acis.Client) *gin.Engine {
	router := gin.Default()

	// gin router just marries endpoint to handler func
	router.GET("/health", handlers.Health)
	router.POST("api/stn-data", handlers.StnData(acisClient))
	router.POST("/api/stn-meta", handlers.StnMeta(acisClient))
	router.POST("/api/multi-stn-data", handlers.MultiStnData(acisClient))
	router.POST("/api/grid-data", handlers.GridData(acisClient))
	router.POST("/api/grid2-data", handlers.Grid2Data(acisClient))
	router.POST("/api/general-data", handlers.GeneralData(acisClient))

	return router
}
