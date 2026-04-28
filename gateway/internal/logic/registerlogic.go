// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"
	"study-go-zero/gateway/internal/svc"
	"study-go-zero/gateway/internal/types"
	"study-go-zero/user/pb/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type RegisterLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RegisterLogic) Register(req *types.RegisterRequest) (resp *types.RegisterResponse, err error) {
	// todo: add your logic here and delete this line
	response, err := l.svcCtx.UserRpc.Register(l.ctx, &user.RegRequest{
		UserName: req.UserName,
		Password: req.Password,
	})
	return &types.RegisterResponse{Ok: response.Ok}, err
}
