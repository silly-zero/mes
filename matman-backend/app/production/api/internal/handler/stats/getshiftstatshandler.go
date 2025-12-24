// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.1

package stats

import (
	"net/http"

	"matman-backend/app/production/api/internal/logic/stats"
	"matman-backend/app/production/api/internal/svc"

	"matman-backend/common/utils/response"
)

// 获取班次统计数据 (看板)
func GetShiftStatsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := stats.NewGetShiftStatsLogic(r.Context(), svcCtx)
		resp, err := l.GetShiftStats()
		if err != nil {
			response.LogicError(r.Context(), w, err)
		} else {
			response.Ok(r.Context(), w, resp)
		}
	}
}
