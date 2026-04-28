package svc

import (
	"fmt"
	"os"
	"study-go-zero/book/internal"
	"study-go-zero/book/internal/config"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	Data   Data
}

type Data struct {
	DB    *gorm.DB      // 数据库实例
	Redis *redis.Client // Redis实例
	// 其他第三方数据组件（消息队列等）
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 初始化DB连接
	var d gorm.Dialector
	switch c.Database.Type {
	case "mysql":
		d = mysql.Open(fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8&parseTime=True&loc=Local", c.Database.User, c.Database.Password, c.Database.Host, c.Database.Port, c.Database.DBName))
	case "sqlite":
		d = sqlite.Open(c.Database.Host)
	default:
		fmt.Fprintf(os.Stderr, "Unknown database type: %s\n", c.Database.Type)
	}
	var database, err = gorm.Open(d)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Database connect: %s\n", err)
	} else {
		// 同步表
		database.AutoMigrate(internal.Book{})
	}
	return &ServiceContext{
		Config: c,
		Data:   Data{DB: database},
	}
}
