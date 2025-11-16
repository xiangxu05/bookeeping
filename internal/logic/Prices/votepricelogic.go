// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Prices

import (
	"context"

	"bookeeping/internal/svc"
	"bookeeping/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type VotePriceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewVotePriceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VotePriceLogic {
	return &VotePriceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *VotePriceLogic) VotePrice(req *types.PriceVoteReq) error {
	// todo: add your logic here and delete this line

	return nil
}
