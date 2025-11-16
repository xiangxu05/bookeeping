// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Items

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListItemsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListItemsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListItemsLogic {
	return &ListItemsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListItemsLogic) ListItems(req *types.ListItemsReq) (resp *types.ItemListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
