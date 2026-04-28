package logic

import (
	"context"
	"errors"
	"study-go-zero/user/internal"
	"time"

	"study-go-zero/user/internal/svc"
	"study-go-zero/user/pb/user"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

const (
	SECRET      = "user-secret"
	AccessTime  = time.Hour * 24     // 一天
	RefreshTime = time.Hour * 24 * 7 // 七天
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LoginLogic) Login(in *user.LoginRequest) (*user.LoginResponse, error) {
	// 查询密码是否正确，正确则生成中两种Token
	first, err := gorm.G[internal.User](l.svcCtx.Data.DB).Where("user_name = ?", in.UserName).First(l.ctx)
	if err != nil {
		return nil, err
	}
	if first.Password != in.Password {
		return &user.LoginResponse{Ok: false}, errors.New("密码错误")
	}
	// token
	at, err := GenerateToken(first.UserID, AccessTime)
	if err != nil {
		return nil, err
	}
	rt, err := GenerateToken(first.UserID, RefreshTime)
	if err != nil {
		return nil, err
	}
	return &user.LoginResponse{
		Ok:           true,
		UserID:       first.UserID,
		AccessToken:  at,
		RefreshToken: rt,
	}, nil
}

func GenerateToken(userID int64, Time time.Duration) (string, error) {
	now := time.Now()
	claims := jwt.MapClaims{
		"userID": userID,
		"exp":    now.Add(Time).Unix(),
		"iat":    now.Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(SECRET))
}
