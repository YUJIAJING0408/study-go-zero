// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"
	"study-go-zero/user/pb/user"

	"study-go-zero/gateway/internal/svc"
	"study-go-zero/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginLogic) Login(req *types.LoginRequest) (resp *types.LoginResponse, err error) {
	loginResponse, err := l.svcCtx.UserRpc.Login(l.ctx, &user.LoginRequest{
		UserName: req.UserName,
		Password: req.Password,
	})
	return &types.LoginResponse{
		Ok:           loginResponse.Ok,
		UserID:       loginResponse.UserID,
		AccessToken:  loginResponse.AccessToken,
		RefreshToken: loginResponse.RefreshToken,
	}, err
}
