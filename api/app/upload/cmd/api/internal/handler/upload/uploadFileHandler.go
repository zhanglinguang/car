package upload

import (
	"car/common/result"
	"fmt"
	"github.com/zeromicro/go-zero/rest/httpx"
	"net/http"

	"car/app/upload/cmd/api/internal/logic/upload"
	"car/app/upload/cmd/api/internal/svc"
	"car/app/upload/cmd/api/internal/types"
)

func UploadFileHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UploadFileReq
		// 解析 FormData
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			result.ParamErrorResult(r, w, err)
			return
		}
		if err := httpx.ParseForm(r, &req); err != nil {
			result.ParamErrorResult(r, w, err)
			return
		}
		// 验证 bizId 是否为空（必填字段）
		if req.BizId == "" {
			result.ParamErrorResult(r, w, fmt.Errorf("bizId is required"))
			return
		}
		// 验证文件是否存在
		file, _, err := r.FormFile("file")
		if err != nil {
			result.ParamErrorResult(r, w, fmt.Errorf("file is required"))
			return
		}
		// 文件存在，关闭文件指针
		file.Close()

		l := upload.NewUploadFileLogic(r.Context(), svcCtx)
		resp, err := l.UploadFile(&req, r)
		result.HttpResult(r, w, resp, err)
	}
}
