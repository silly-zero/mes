// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.1

package task

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"matman-backend/app/production/api/internal/logic/task"
	"matman-backend/app/production/api/internal/svc"
	"matman-backend/app/production/api/internal/types"

	"matman-backend/common/utils/response"
)

// 查询任务列表 (支持按物料名称搜索)
func ListTasksHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ListTasksRequest
		if err := httpx.Parse(r, &req); err != nil {
			response.ClientError(r.Context(), w, response.RequestError, err.Error())
			return
		}

		l := task.NewListTasksLogic(r.Context(), svcCtx)
		resp, err := l.ListTasks(&req)
		if err != nil {
			response.LogicError(r.Context(), w, err)
		} else {
			response.Ok(r.Context(), w, resp)
		}
	}
}
