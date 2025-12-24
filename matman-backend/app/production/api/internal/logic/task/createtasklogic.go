// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.1

package task

import (
    "context"
    prodModel "matman-backend/app/production/data/model"
    matModel "matman-backend/app/material/data/model"
    "matman-backend/common/utils/response"
    "strings"
    "time"

    "matman-backend/app/production/api/internal/svc"
    "matman-backend/app/production/api/internal/types"

    "github.com/zeromicro/go-zero/core/logx"
)

type CreateTaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 创建生产任务
func NewCreateTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTaskLogic {
	return &CreateTaskLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}
func (l *CreateTaskLogic) CreateTask(req *types.CreateTaskRequest) (resp *types.ProductionTaskInfo, err error) {
	// 1. 验证关联物料是否存在，并获取当前价格
    mat, err := l.svcCtx.MaterialModel.FindOneByCode(l.ctx, req.MaterialCode)
    if err != nil {
        if err == matModel.ErrNotFound {
            return nil, response.NewBizError(400, "关联物料不存在")
        }
        l.Logger.Errorf("CreateTask FindMaterial error: %v", err)
        return nil, response.NewBizError(500, "系统内部错误")
    }

	// 2. 构建生产任务实体
	newTask := &prodModel.ProductionTasks{
		TaskNo:       req.TaskNo,
		MaterialCode: req.MaterialCode,
		PlanQuantity: int64(req.PlanQuantity),
		UnitPrice:    mat.Price, // 核心：记录价格快照
		ShiftType:    0,         // 0: 未指派
		Status:       1,         // 1: 待生产/进行中
		// StartTime, EndTime 默认为 null
	}

	// 3. 写入数据库
	res, err := l.svcCtx.ProductionModel.Insert(l.ctx, newTask)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate entry") {
			return nil, response.NewBizError(400, "任务编号已存在")
		}
		l.Logger.Errorf("CreateTask Insert error: %v", err)
		return nil, response.NewBizError(500, "创建任务失败")
	}

	lastId, _ := res.LastInsertId()

	// 4. 返回结果
	return &types.ProductionTaskInfo{
		ID:           lastId,
		TaskNo:       newTask.TaskNo,
		MaterialCode: newTask.MaterialCode,
		MaterialName: mat.Name, // 直接使用刚才查出来的名称
		MaterialSpec: mat.Spec.String,
		PlanQuantity: int(newTask.PlanQuantity),
		UnitPrice:    newTask.UnitPrice,
		ShiftType:    int(newTask.ShiftType),
		Status:       int(newTask.Status),
		CreatedAt:    time.Now().Format(time.RFC3339),
		UpdatedAt:    time.Now().Format(time.RFC3339),
	}, nil
}
