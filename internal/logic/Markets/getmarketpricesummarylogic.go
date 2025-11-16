// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Markets

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMarketPriceSummaryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetMarketPriceSummaryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMarketPriceSummaryLogic {
	return &GetMarketPriceSummaryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMarketPriceSummaryLogic) GetMarketPriceSummary(req *types.MarketSummaryQuery) (resp *types.MarketSummaryResp, err error) {
	// todo: add your logic here and delete this line

	return
}
