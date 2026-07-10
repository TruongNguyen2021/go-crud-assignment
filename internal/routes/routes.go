package routes

import (
	"go-crud-assignment/internal/handlers"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Product *handlers.ProductHandler
}

func SetupRouter(h *Handlers) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		api.GET("/products", h.Product.ListProducts)
		api.GET("/products/:id", h.Product.GetProductDetail)
		api.POST("/products", h.Product.CreateProduct)
		api.PUT("/products/:id", h.Product.UpdateProduct)
		api.DELETE("/products/:id", h.Product.DeleteProduct)
	}

	return r
}
