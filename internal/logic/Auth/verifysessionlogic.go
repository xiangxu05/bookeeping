// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Auth

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type VerifySessionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewVerifySessionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VerifySessionLogic {
	return &VerifySessionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *VerifySessionLogic) VerifySession(req *types.SessionVerifyReq) (resp *types.SessionVerifyResp, err error) {
	// todo: add your logic here and delete this line

	return
}
