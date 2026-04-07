package http

import (
	"net/http"
	"strconv"

	"backend/internal/domain"

	"github.com/labstack/echo/v4"
)

type ProductHandler struct {
	PUsecase domain.ProductUsecase
}

func NewProductHandler(e *echo.Echo, pu domain.ProductUsecase) {
	handler := &ProductHandler{
		PUsecase: pu,
	}
	api := e.Group("/api/products")
	api.GET("", handler.Fetch)
	api.GET("/:id", handler.GetByID)
	api.POST("", handler.Store)
	api.PUT("/:id", handler.Update)
	api.DELETE("/:id", handler.Delete)
}

func (h *ProductHandler) Fetch(c echo.Context) error {
	ctx := c.Request().Context()
	products, err := h.PUsecase.Fetch(ctx)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}
	if products == nil {
		products = []domain.Product{}
	}
	return c.JSON(http.StatusOK, products)
}

func (h *ProductHandler) GetByID(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid product id"})
	}

	ctx := c.Request().Context()
	product, err := h.PUsecase.GetByID(ctx, id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "product not found"})
	}
	return c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) Store(c echo.Context) error {
	var product domain.Product
	if err := c.Bind(&product); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}

	ctx := c.Request().Context()
	if err := h.PUsecase.Store(ctx, &product); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	return c.JSON(http.StatusCreated, product)
}

func (h *ProductHandler) Update(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid product id"})
	}

	var product domain.Product
	if err := c.Bind(&product); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}
	product.ID = id

	ctx := c.Request().Context()
	if err := h.PUsecase.Update(ctx, &product); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	return c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) Delete(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "invalid product id"})
	}

	ctx := c.Request().Context()
	if err := h.PUsecase.Delete(ctx, id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	return c.NoContent(http.StatusNoContent)
}
