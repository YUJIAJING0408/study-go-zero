package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf
	Database Database
}
type Database struct {
	Type     string
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}
