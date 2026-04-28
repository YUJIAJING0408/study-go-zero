// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"study-go-zero/book/pb/book"

	"study-go-zero/gateway/internal/svc"
	"study-go-zero/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetListLogic {
	return &GetListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetListLogic) GetList(req *types.BookRequest) (*types.BookResponse, error) {
	if value, ok := l.ctx.Value("userID").(json.Number); ok {
		fmt.Println(value)
	}

	listBooksResponse, err := l.svcCtx.BookRpc.List(l.ctx, &book.ListBooksRequest{
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	var res types.BookResponse
	for _, book := range listBooksResponse.Books {
		res.Books = append(res.Books, types.Book{
			Name:  book.Name,
			Price: book.Price,
		})
	}
	return &res, nil
}
