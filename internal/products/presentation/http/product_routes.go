package http

import (
	"clean-architecture/internal/products/application"
	"clean-architecture/internal/products/infrastructure"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterProductRoutes(router *gin.RouterGroup, db *gorm.DB) {
	productRepository := infrastructure.NewGormProductRepository(db)

	createProductUseCase := application.NewCreateProductUseCase(productRepository)
	listProductsUseCase := application.NewListProductsUseCase(productRepository)
	getProductByIDUseCase := application.NewGetProductByIDUseCase(productRepository)
	updateProductUseCase := application.NewUpdateProductUseCase(productRepository)
	deleteProductUseCase := application.NewDeleteProductUseCase(productRepository)

	productHandler := NewProductHandler(
		createProductUseCase,
		listProductsUseCase,
		getProductByIDUseCase,
		updateProductUseCase,
		deleteProductUseCase,
	)

	products := router.Group("/products")
	{
		products.POST("", productHandler.Create)
		products.GET("", productHandler.List)
		products.GET("/:id", productHandler.GetByID)
		products.PUT("/:id", productHandler.Update)
		products.DELETE("/:id", productHandler.Delete)
	}
}
