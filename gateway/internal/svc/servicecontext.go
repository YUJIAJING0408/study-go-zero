// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package svc

import (
	"study-go-zero/book/bookclient"
	"study-go-zero/gateway/internal/config"
	"study-go-zero/order/orderclient"
	"study-go-zero/user/userclient"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config   config.Config
	UserRpc  userclient.User
	BookRpc  bookclient.Book
	OrderRpc orderclient.Order
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:  c,
		UserRpc: userclient.NewUser(zrpc.MustNewClient(c.UserRpc)),
		BookRpc: bookclient.NewBook(zrpc.MustNewClient(c.BookRpc)),
	}
}
