package service

import (
	_entities "github.com/ittikorn/smartraiseepaya-backend/entities"
	_model "github.com/ittikorn/smartraiseepaya-backend/pkg/product/model"
	_productRepository "github.com/ittikorn/smartraiseepaya-backend/pkg/product/repository"
	"github.com/labstack/echo/v5"
)

type productServiceImpl struct {
	productRepository _productRepository.ProductRepository
	logger            echo.Logger
}

func NewProductServiceImpl(
	productRepository _productRepository.ProductRepository,
	logger echo.Logger,
) ProductService {
	return &productServiceImpl{
		productRepository: productRepository,
		logger:            logger,
	}
}