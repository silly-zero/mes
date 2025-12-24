// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.1

package task

import (
	"context"
	"database/sql"
	prodModel "matman-backend/app/production/data/model"
	"matman-backend/common/utils/response"
	"time"

	"matman-backend/app/production/api/internal/svc"
	"matman-backend/app/production/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type AssignTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 指派任务 (设置班次和开始时间)
func NewAssignTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AssignTaskLogic {
	return &AssignTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AssignTaskLogic) AssignTask(req *types.AssignTaskRequest) (resp *types.GeneralSuccessResponse, err error) {
	// 1. 验证参数
	if req.ShiftType < 1 || req.ShiftType > 3 {
		return nil, response.NewBizError(400, "无效的班次类型 (1:早, 2:中, 3:晚)")
	}
	// 尝试解析时间字符串
	// 你的前端可能传 "2006-01-02 15:04:05" 或 RFC3339，这里假设是标准 DB 格式
	// 建议前端传标准格式，或者这里灵活处理。此处示例按 RFC3339 或常用格式
	parseTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.StartTime, time.Local)
	if err != nil {
		// 尝试 RFC3339
		parseTime, err = time.Parse(time.RFC3339, req.StartTime)
		if err != nil {
			return nil, response.NewBizError(400, "无效的时间格式，请使用 YYYY-MM-DD HH:mm:ss")
		}
	}

	// 2. 查找任务
	task, err := l.svcCtx.ProductionModel.FindOne(l.ctx, uint64(req.ID))
	if err != nil {
		if err == prodModel.ErrNotFound {
			return nil, response.NewBizError(404, "任务未找到")
		}
		return nil, response.NewBizError(500, "系统错误")
	}

	// 3. 更新字段
	task.ShiftType = int64(req.ShiftType)
	task.StartTime = sql.NullTime{Time: parseTime, Valid: true}

	// 4. 保存
	err = l.svcCtx.ProductionModel.Update(l.ctx, task)
	if err != nil {
		l.Logger.Errorf("AssignTask Update error: %v", err)
		return nil, response.NewBizError(500, "指派失败")
	}

	return &types.GeneralSuccessResponse{Success: true}, nil
}
