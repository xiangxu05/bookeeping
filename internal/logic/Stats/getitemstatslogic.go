// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Stats

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetItemStatsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetItemStatsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetItemStatsLogic {
	return &GetItemStatsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetItemStatsLogic) GetItemStats(req *types.ItemStatsQuery) (resp *types.ItemStatsResp, err error) {
	// todo: add your logic here and delete this line

	return
}
