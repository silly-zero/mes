// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.1

package task

import (
	"context"
	prodModel "matman-backend/app/production/data/model"
	"matman-backend/common/utils/response"

	"matman-backend/app/production/api/internal/svc"
	"matman-backend/app/production/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 删除任务
func NewDeleteTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteTaskLogic {
	return &DeleteTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteTaskLogic) DeleteTask(req *types.TaskIDRequest) (resp *types.GeneralSuccessResponse, err error) {
	err = l.svcCtx.ProductionModel.Delete(l.ctx, uint64(req.ID))
	if err != nil {
		if err == prodModel.ErrNotFound {
			// 未找到也算成功
			return &types.GeneralSuccessResponse{Success: true}, nil
		}
		l.Logger.Errorf("DeleteTask error: %v", err)
		return nil, response.NewBizError(500, "删除失败")
	}

	return &types.GeneralSuccessResponse{Success: true}, nil
}
