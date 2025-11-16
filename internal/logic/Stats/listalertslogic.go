// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Stats

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAlertsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListAlertsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAlertsLogic {
	return &ListAlertsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListAlertsLogic) ListAlerts(req *types.AlertQueryReq) (resp *types.AlertResp, err error) {
	// todo: add your logic here and delete this line

	return
}
