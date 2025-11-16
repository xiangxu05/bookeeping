// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Stats

import (
	"net/http"

	"bookeeping/internal/logic/Stats"
	"bookeeping/internal/svc"
	"bookeeping/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetHeatmapHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.HeatmapReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := Stats.NewGetHeatmapLogic(r.Context(), svcCtx)
		resp, err := l.GetHeatmap(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
