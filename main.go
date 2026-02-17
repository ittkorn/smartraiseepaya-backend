package main

import (
	"github.com/ittikorn/smartraiseepaya-backend/config"
	"github.com/ittikorn/smartraiseepaya-backend/database"
	"github.com/ittikorn/smartraiseepaya-backend/logger"
	"github.com/ittikorn/smartraiseepaya-backend/server"
)

func main() {
	conf := config.ConfigGetting()
	db := database.NewMySQLDatabase(conf.Database)

	server := server.NewEchoServer(conf, db)
	server.Start()

	logger.Init()
	defer logger.Log.Sync()

	logger.Log.Info("App started")
}
