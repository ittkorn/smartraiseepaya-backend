package databases

import (
	"fmt"
	"log"
	"sync"
	"github.com/ittikorn/smartraiseepaya-backend/config"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type mysqlDatabase struct {
	*gorm.DB
}

var (
	mysqlDatabaseInstace *mysqlDatabase
	once                    sync.Once
)

func NewMySQLDatabase(conf *config.Database) Database {
	once.Do(func() {

	//ConnectDatabase 
		dsn := fmt.Sprintf(
			"%s:%s@tcp(%s:%d)/%s?parseTime=true&loc=Local",
			conf.User,
			conf.Password,
			conf.Host,
			conf.Port,
			conf.DBName,
		)

		conn, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err != nil {
			panic(err)
		}

		log.Printf("Connected to database %s", conf.DBName)

		mysqlDatabaseInstace = &mysqlDatabase{conn}
	})

	return mysqlDatabaseInstace
}

func (db *mysqlDatabase) Connect() *gorm.DB {
	return mysqlDatabaseInstace.DB
}
