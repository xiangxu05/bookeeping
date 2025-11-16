// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Stats

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMarketStatsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetMarketStatsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMarketStatsLogic {
	return &GetMarketStatsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMarketStatsLogic) GetMarketStats(req *types.MarketStatsQuery) (resp *types.MarketStatsResp, err error) {
	// todo: add your logic here and delete this line

	return
}
