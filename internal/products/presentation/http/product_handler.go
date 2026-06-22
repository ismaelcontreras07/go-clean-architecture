package http

import (
	"errors"
	"net/http"
	"strconv"

	"clean-architecture/internal/products/application"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	createUseCase *application.CreateProductUseCase
	listUseCase   *application.ListProductsUseCase
	getUseCase    *application.GetProductByIDUseCase
	updateUseCase *application.UpdateProductUseCase
	deleteUseCase *application.DeleteProductUseCase
}

func NewProductHandler(
	createUseCase *application.CreateProductUseCase,
	listUseCase *application.ListProductsUseCase,
	getUseCase *application.GetProductByIDUseCase,
	updateUseCase *application.UpdateProductUseCase,
	deleteUseCase *application.DeleteProductUseCase,
) *ProductHandler {
	return &ProductHandler{
		createUseCase: createUseCase,
		listUseCase:   listUseCase,
		getUseCase:    getUseCase,
		updateUseCase: updateUseCase,
		deleteUseCase: deleteUseCase,
	}
}

func (h *ProductHandler) Create(c *gin.Context) {
	var request CreateProductRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	output, err := h.createUseCase.Execute(application.CreateProductInput{
		Name:        request.Name,
		Description: request.Description,
		Price:       request.Price,
		Stock:       request.Stock,
	})

	if err != nil {
		handleProductError(c, err)
		return
	}

	c.JSON(http.StatusCreated, output)
}

func (h *ProductHandler) List(c *gin.Context) {
	output, err := h.listUseCase.Execute()
	if err != nil {
		handleProductError(c, err)
		return
	}

	c.JSON(http.StatusOK, output)
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	id, ok := getIDParam(c)
	if !ok {
		return
	}

	output, err := h.getUseCase.Execute(id)
	if err != nil {
		handleProductError(c, err)
		return
	}

	c.JSON(http.StatusOK, output)
}

func (h *ProductHandler) Update(c *gin.Context) {
	id, ok := getIDParam(c)
	if !ok {
		return
	}

	var request UpdateProductRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	output, err := h.updateUseCase.Execute(application.UpdateProductInput{
		ID:          id,
		Name:        request.Name,
		Description: request.Description,
		Price:       request.Price,
		Stock:       request.Stock,
	})

	if err != nil {
		handleProductError(c, err)
		return
	}

	c.JSON(http.StatusOK, output)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	id, ok := getIDParam(c)
	if !ok {
		return
	}

	err := h.deleteUseCase.Execute(id)
	if err != nil {
		handleProductError(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}

func getIDParam(c *gin.Context) (uint, bool) {
	idParam := c.Param("id")

	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid id",
		})
		return 0, false
	}

	return uint(id), true
}

func handleProductError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, application.ErrProductNotFound):
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})

	case errors.Is(err, application.ErrProductNameRequired),
		errors.Is(err, application.ErrProductPriceInvalid),
		errors.Is(err, application.ErrProductStockInvalid):
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})

	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
	}
}
