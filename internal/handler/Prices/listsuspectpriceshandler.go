// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Prices

import (
	"net/http"

	"bookeeping/internal/logic/Prices"
	"bookeeping/internal/svc"
	"bookeeping/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ListSuspectPricesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ListSuspectPricesReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := Prices.NewListSuspectPricesLogic(r.Context(), svcCtx)
		resp, err := l.ListSuspectPrices(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
