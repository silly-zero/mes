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

// 指派任务 (设置班次和开始时间)
func AssignTaskHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AssignTaskRequest
		if err := httpx.Parse(r, &req); err != nil {
			response.ClientError(r.Context(), w, response.RequestError, err.Error())
			return
		}

		l := task.NewAssignTaskLogic(r.Context(), svcCtx)
		resp, err := l.AssignTask(&req)
		if err != nil {
			response.LogicError(r.Context(), w, err)
		} else {
			response.Ok(r.Context(), w, resp)
		}
	}
}
