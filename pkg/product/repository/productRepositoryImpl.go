package repository

import (
	"fmt"

	"github.com/ittikorn/smartraiseepaya-backend/database"
	_entites "github.com/ittikorn/smartraiseepaya-backend/entities"
	_model "github.com/ittikorn/smartraiseepaya-backend/pkg/product/model"
	"github.com/labstack/echo/v5"
	//"gorm.io/gorm"
	//"errors"
	
)

type productRepositoryImpl struct {
	db     database.Database
	logger echo.Logger
}

func NewProductRepositoryImpl(db database.Database, logger echo.Logger) ProductRepository {
	return &productRepositoryImpl{
		db:     db,
		logger: logger,
	}
}