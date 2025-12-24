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

type FinishTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 结束任务
func NewFinishTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FinishTaskLogic {
	return &FinishTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}
func (l *FinishTaskLogic) FinishTask(req *types.FinishTaskRequest) (resp *types.GeneralSuccessResponse, err error) {
	// 1. 解析时间
	parseTime, err := time.ParseInLocation("2006-01-02 15:04:05", req.EndTime, time.Local)
	if err != nil {
		parseTime, err = time.Parse(time.RFC3339, req.EndTime)
		if err != nil {
			return nil, response.NewBizError(400, "无效的时间格式")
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

	// 3. 校验状态 (可选)
	if task.Status == 2 {
		return &types.GeneralSuccessResponse{Success: true}, nil // 已经是完成状态，幂等处理
	}

	// 4. 更新状态和结束时间
	task.Status = 2 // 已完成
	task.EndTime = sql.NullTime{Time: parseTime, Valid: true}

	// 5. 保存
	err = l.svcCtx.ProductionModel.Update(l.ctx, task)
	if err != nil {
		l.Logger.Errorf("FinishTask Update error: %v", err)
		return nil, response.NewBizError(500, "操作失败")
	}

	return &types.GeneralSuccessResponse{Success: true}, nil
}
