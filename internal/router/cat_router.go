package router

import (
	"github.com/ShivpujanKr-NITJsr/internal/handler"
	"github.com/gin-gonic/gin"
)

func RegisterCatRoutes(
	api *gin.RouterGroup,
	catHandler *handler.CatHandler,
) {
	cats := api.Group("/cats")

	{
		cats.POST("", catHandler.CreateCat)

		cats.GET("/:id", catHandler.GetCat)

		cats.GET("", catHandler.GetCats)

		cats.PUT("/:id", catHandler.UpdateCat)

		cats.DELETE("/:id", catHandler.DeleteCat)
	}
}
