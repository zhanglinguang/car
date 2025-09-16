package journey

import (
	"car/common/result"
	"net/http"

	"car/app/journey/cmd/api/internal/logic/journey"
	"car/app/journey/cmd/api/internal/svc"
	"car/app/journey/cmd/api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func IndexHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.JourneyIndexReq
		if err := httpx.Parse(r, &req); err != nil {
			result.ParamErrorResult(r, w, err)
			return
		}
		l := journey.NewIndexLogic(r.Context(), svcCtx)
		resp, err := l.Index(&req)
		result.HttpResult(r, w, resp, err)

	}
}
