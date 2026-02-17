package controller

import (
	"github.com/labstack/echo/v5"
)

type productController interface {
    CreateProduct(ctx echo.Context) error
}