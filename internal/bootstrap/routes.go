package bootstrap

import (
	producthttp "clean-architecture/internal/products/presentation/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.Engine, db *gorm.DB) {
	api := router.Group("/api")

	producthttp.RegisterProductRoutes(api, db)
}
