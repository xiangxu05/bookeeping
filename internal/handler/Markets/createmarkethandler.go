// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Markets

import (
	"net/http"

	"bookeeping/internal/logic/Markets"
	"bookeeping/internal/svc"
	"bookeeping/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func CreateMarketHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateMarketReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := Markets.NewCreateMarketLogic(r.Context(), svcCtx)
		resp, err := l.CreateMarket(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
