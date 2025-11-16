// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Markets

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateMarketLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateMarketLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateMarketLogic {
	return &CreateMarketLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateMarketLogic) CreateMarket(req *types.CreateMarketReq) (resp *types.MarketResp, err error) {
	// todo: add your logic here and delete this line

	return
}
