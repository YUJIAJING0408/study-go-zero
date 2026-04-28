package svc

import (
	"context"
	"fmt"
	"os"
	"study-go-zero/user/internal"
	"study-go-zero/user/internal/config"

	"github.com/bwmarrin/snowflake"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config    config.Config
	Data      Data
	Snowflake *snowflake.Node // 分布式雪花算法节点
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
		database.AutoMigrate(&internal.User{})
	}
	// 初始化Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr: c.Redis.Host,
	})
	if redisClient.Ping(context.Background()).Err() != nil {
		fmt.Fprintf(os.Stderr, "Redis connect: %s\n", err)
	}
	// 初始化雪花算法
	node, err := snowflake.NewNode(c.Snowflake.Node)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Snowflake node create: %s\n", err)
	}
	return &ServiceContext{
		Config:    c,
		Data:      Data{DB: database, Redis: redisClient},
		Snowflake: node,
	}
}
