// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.1

package svc

import (
	"matman-backend/app/production/api/internal/config"
	prodModel "matman-backend/app/production/data/model"
	// 引用 material 的 model 包 (因为在同一个 monorepo，可以直接引用)
	matModel "matman-backend/app/material/data/model"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config          config.Config
	ProductionModel prodModel.ProductionTasksModel
	MaterialModel   matModel.MaterialsModel // 直接复用 material 的 model
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.Database.DataSource)
	return &ServiceContext{
		Config:          c,
		ProductionModel: prodModel.NewProductionTasksModel(conn),
		MaterialModel:   matModel.NewMaterialsModel(conn), // 连接同一个库
	}
}
