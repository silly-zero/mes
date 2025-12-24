// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.1

package task

import (
	"context"
	"matman-backend/common/utils/response"
	"time"

	"matman-backend/app/production/api/internal/svc"
	"matman-backend/app/production/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListTasksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查询任务列表 (支持按物料名称搜索)
func NewListTasksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTasksLogic {
	return &ListTasksLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListTasksLogic) ListTasks(req *types.ListTasksRequest) (resp *types.ListTasksResponse, err error) {
	// 1. 处理分页默认值
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}

	// 2. 调用 Model 的自定义 JOIN 查询
	// 传入搜索条件：物料名称、状态、班次
	list, total, err := l.svcCtx.ProductionModel.FindAllWithMaterial(
		l.ctx,
		page,
		pageSize,
		req.MaterialName,
		req.Status,
		req.ShiftType,
	)
	if err != nil {
		l.Logger.Errorf("ListTasks error: %v", err)
		return nil, response.NewBizError(500, "查询任务列表失败")
	}

	// 3. 转换 Entity -> DTO
	var tasks []types.ProductionTaskInfo
	for _, item := range list {
		// 处理时间字段，允许为 nil
		var startTimeStr, endTimeStr string
		if item.StartTime.Valid {
			startTimeStr = item.StartTime.Time.Format(time.RFC3339)
		}
		if item.EndTime.Valid {
			endTimeStr = item.EndTime.Time.Format(time.RFC3339)
		}

		tasks = append(tasks, types.ProductionTaskInfo{
			ID:           int64(item.Id),
			TaskNo:       item.TaskNo,
			MaterialCode: item.MaterialCode,
			MaterialName: item.MaterialName,        // JOIN 查出的字段
			MaterialSpec: item.MaterialSpec.String, // JOIN 查出的字段
			PlanQuantity: int(item.PlanQuantity),
			UnitPrice:    item.UnitPrice,
			ShiftType:    int(item.ShiftType),
			Status:       int(item.Status),
			StartTime:    startTimeStr,
			EndTime:      endTimeStr,
			CreatedAt:    item.CreatedAt.Format(time.RFC3339),
			UpdatedAt:    item.UpdatedAt.Format(time.RFC3339),
		})
	}

	return &types.ListTasksResponse{
		Tasks: tasks,
		Total: total,
	}, nil
}
