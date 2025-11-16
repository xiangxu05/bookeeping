// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Auth

import (
	"net/http"

	"bookeeping/internal/logic/Auth"
	"bookeeping/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetCurrentUserHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := Auth.NewGetCurrentUserLogic(r.Context(), svcCtx)
		resp, err := l.GetCurrentUser()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
