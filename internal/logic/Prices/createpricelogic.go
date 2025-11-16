// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Prices

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePriceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreatePriceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePriceLogic {
	return &CreatePriceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreatePriceLogic) CreatePrice(req *types.CreatePriceReq) (resp *types.PriceResp, err error) {
	// todo: add your logic here and delete this line

	return
}
