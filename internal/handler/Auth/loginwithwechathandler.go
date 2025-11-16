// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package Auth

import (
	"net/http"

	"bookeeping/internal/logic/Auth"
	"bookeeping/internal/svc"
	"bookeeping/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func LoginWithWechatHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.LoginWechatReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := Auth.NewLoginWithWechatLogic(r.Context(), svcCtx)
		resp, err := l.LoginWithWechat(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
