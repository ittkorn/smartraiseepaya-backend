package server

import (
	_productController "github.com/ittikorn/smartstock/pkg/product/controller"
	_productRepository "github.com/ittikorn/smartstock/pkg/product/repository"
	_productService "github.com/ittikorn/smartstock/pkg/product/service"
)

func (s *echoServer) initProductRouter() {
	router := s.app.Group("/v1/product")

	productRepository := _productRepository.NewproductRepositoryImpl(s.db, s.app.Logger)

	productService := _productService.NewproductServiceImpl(
		productRepository,
		s.app.Logger,
	)

	productController := _productController.NewproductControllerImpl(productService, s.app.Logger)

	router.POST("/historyfilter", productController.FilterStockHistory)

}
