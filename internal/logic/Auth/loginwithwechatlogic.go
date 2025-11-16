// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Auth

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginWithWechatLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLoginWithWechatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginWithWechatLogic {
	return &LoginWithWechatLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LoginWithWechatLogic) LoginWithWechat(req *types.LoginWechatReq) (resp *types.LoginResp, err error) {
	// todo: add your logic here and delete this line

	return
}
