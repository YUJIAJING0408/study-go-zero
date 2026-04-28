package logic

import (
	"context"
	"study-go-zero/book/internal"

	"study-go-zero/book/internal/svc"
	"study-go-zero/book/pb/book"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type ListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListLogic {
	return &ListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListLogic) List(in *book.ListBooksRequest) (*book.ListBooksResponse, error) {
	res, err := gorm.G[internal.Book](l.svcCtx.Data.DB).Limit(int(in.PageSize)).Offset(int(in.PageSize * (in.Page - 1))).Find(l.ctx)
	if err != nil {
		return nil, err
	}
	var bs = make([]*book.BookInfo, 0, int(in.PageSize))

	for _, b := range res {
		bs = append(bs, &book.BookInfo{
			Name:  b.Name,
			Price: b.Price,
		})
	}

	return &book.ListBooksResponse{
		Books: bs,
	}, nil
}
