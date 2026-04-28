package logic

import (
	"context"
	"study-go-zero/user/internal"

	"study-go-zero/user/internal/svc"
	"study-go-zero/user/pb/user"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RegisterLogic) Register(in *user.RegRequest) (*user.RegResponse, error) {
	// 业务逻辑
	var u = &internal.User{
		UserID:   l.svcCtx.Snowflake.Generate().Int64(),
		UserName: in.UserName,
		Password: in.Password,
	}
	err := gorm.G[internal.User](l.svcCtx.Data.DB).Create(l.ctx, u)
	if err != nil {
		return nil, err
	}
	return &user.RegResponse{Ok: true}, nil
}
