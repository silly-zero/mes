// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.1

package stats

import (
	"context"
	prodModel "matman-backend/app/production/data/model"
	"matman-backend/common/utils/response"

	"matman-backend/app/production/api/internal/svc"
	"matman-backend/app/production/api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetShiftStatsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取班次统计数据 (看板)
func NewGetShiftStatsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetShiftStatsLogic {
	return &GetShiftStatsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}
func (l *GetShiftStatsLogic) GetShiftStats() (resp *types.GetShiftStatsResponse, err error) {
	// 1. 调用 Model 聚合查询
	stats, err := l.svcCtx.ProductionModel.GetShiftStats(l.ctx)
	if err != nil {
		l.Logger.Errorf("GetShiftStats error: %v", err)
		return nil, response.NewBizError(500, "获取统计数据失败")
	}

	// 2. 数据补全处理
	// 数据库只返回有数据的班次，我们需要确保返回 1,2,3 三个班次的数据，没有则补0
	statsMap := make(map[int64]*prodModel.ShiftStatItem)
	for _, s := range stats {
		statsMap[s.ShiftType] = s
	}

	var resStats []types.ShiftStatItem
	for i := 1; i <= 3; i++ { // 1:早班, 2:中班, 3:晚班
		item, ok := statsMap[int64(i)]
		if ok {
			resStats = append(resStats, types.ShiftStatItem{
				ShiftType:       int(item.ShiftType),
				TotalCount:      item.TotalCount,
				TotalAmount:     item.TotalAmount,
				UnfinishedCount: item.UnfinishedCount,
			})
		} else {
			// 补零
			resStats = append(resStats, types.ShiftStatItem{
				ShiftType:       i,
				TotalCount:      0,
				TotalAmount:     0,
				UnfinishedCount: 0,
			})
		}
	}

	return &types.GetShiftStatsResponse{
		Stats: resStats,
	}, nil
}
