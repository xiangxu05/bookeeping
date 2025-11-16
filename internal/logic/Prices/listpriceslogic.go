// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Prices

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPricesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPricesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPricesLogic {
	return &ListPricesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListPricesLogic) ListPrices(req *types.ListPricesReq) (resp *types.PriceListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
