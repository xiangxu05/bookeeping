// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Prices

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CommentPriceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCommentPriceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CommentPriceLogic {
	return &CommentPriceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CommentPriceLogic) CommentPrice(req *types.PriceCommentReq) (resp *types.PriceCommentResp, err error) {
	// todo: add your logic here and delete this line

	return
}
