// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Markets

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListNearbyMarketsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListNearbyMarketsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListNearbyMarketsLogic {
	return &ListNearbyMarketsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListNearbyMarketsLogic) ListNearbyMarkets(req *types.NearbyMarketsReq) (resp *types.NearbyMarketsResp, err error) {
	// todo: add your logic here and delete this line

	return
}
