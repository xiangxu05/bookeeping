// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Items

import (
	"net/http"

	"bookeeping/internal/logic/Items"
	"bookeeping/internal/svc"
	"bookeeping/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func CreateItemHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateItemReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := Items.NewCreateItemLogic(r.Context(), svcCtx)
		resp, err := l.CreateItem(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
