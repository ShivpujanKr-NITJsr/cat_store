package router

import (
	"github.com/ShivpujanKr-NITJsr/internal/handler"
	"github.com/gin-gonic/gin"
)

type Handlers struct {
	CatHandler *handler.CatHandler
}

func SetUpRouter(h *Handlers) *gin.Engine {
	// Create main Gin router.
	router := gin.Default()

	// API version group.
	api := router.Group("/api/v1")

	// Register individual module routes.

	RegisterCatRoutes(api, h.CatHandler)
	return router
}
