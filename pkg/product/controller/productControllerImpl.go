package controller

import (
	"net/http"
	//"strconv"
	_entities "github.com/ittikorn/smartraiseepaya-backend/entities"
	custom "github.com/ittikorn/smartraiseepaya-backend/pkg/custom"
	_model "github.com/ittikorn/smartraiseepaya-backend/pkg/product/model"
	_productService "github.com/ittikorn/smartraiseepaya-backend/pkg/product/service"
	"github.com/labstack/echo/v5"
)

type productControllerImpl struct {
	productService _productService.productService
	logger         echo.Logger
}

func NewProductControllerImpl(
	productService _productService.productService,
	logger echo.Logger) productController {
	return &productControllerImpl{
		productService: productService,
		logger:         logger}
}


func (c *productControllerImpl) CreateProduct(ctx echo.Context) error {
	return nil
}