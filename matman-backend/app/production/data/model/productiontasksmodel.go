package model

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ ProductionTasksModel = (*customProductionTasksModel)(nil)

type (
	// ProductionTasksModel is an interface to be customized, add more methods here,
	// and implement the added methods in customProductionTasksModel.
	ProductionTasksModel interface {
		productionTasksModel
		withSession(session sqlx.Session) ProductionTasksModel
		FindAllWithMaterial(ctx context.Context, page, pageSize int, materialName string, status, shiftType int) ([]*TaskWithMaterial, int64, error)
		GetShiftStats(ctx context.Context) ([]*ShiftStatItem, error)
	}

	customProductionTasksModel struct {
		*defaultProductionTasksModel
	}
	// TaskWithMaterial 是一个扩展结构，用于接收 JOIN 结果
	// 注意：这里利用了 sqlx 的 tag 映射，materials 表的字段需要别名
	TaskWithMaterial struct {
		ProductionTasks                // 嵌入基础结构
		MaterialName    string         `db:"material_name"` // 来自 materials.name
		MaterialSpec    sql.NullString `db:"material_spec"` // 来自 materials.spec
	}

	// ShiftStatItem 统计结果结构
	ShiftStatItem struct {
		ShiftType       int64 `db:"shift_type"`
		TotalCount      int64 `db:"total_count"`
		TotalAmount     int64 `db:"total_amount"`
		UnfinishedCount int64 `db:"unfinished_count"`
	}
)

// NewProductionTasksModel returns a model for the database table.
func NewProductionTasksModel(conn sqlx.SqlConn) ProductionTasksModel {
	return &customProductionTasksModel{
		defaultProductionTasksModel: newProductionTasksModel(conn),
	}
}

func (m *customProductionTasksModel) withSession(session sqlx.Session) ProductionTasksModel {
	return NewProductionTasksModel(sqlx.NewSqlConnFromSession(session))
}

// FindAllWithMaterial 关联查询实现
func (m *customProductionTasksModel) FindAllWithMaterial(ctx context.Context, page, pageSize int, materialName string, status, shiftType int) ([]*TaskWithMaterial, int64, error) {
	var query strings.Builder
	var args []interface{}

	// 1. 构建查询语句 (LEFT JOIN materials)
	// t: production_tasks, m: materials
	baseQuery := fmt.Sprintf(`
		FROM %s t 
		LEFT JOIN materials m ON t.material_code = m.code 
		WHERE 1=1`, m.table)

	query.WriteString(baseQuery)

	// 2. 动态条件
	if materialName != "" {
		query.WriteString(" AND m.name LIKE ?")
		args = append(args, "%"+materialName+"%")
	}
	if status != 0 {
		query.WriteString(" AND t.status = ?")
		args = append(args, status)
	}
	if shiftType != 0 {
		query.WriteString(" AND t.shift_type = ?")
		args = append(args, shiftType)
	}

	// 3. 先查总数
	countQuery := "SELECT count(t.id) " + query.String()
	var total int64
	err := m.conn.QueryRowCtx(ctx, &total, countQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return nil, 0, nil
	}

	// 4. 查数据 (选择 t.* 和 m.name)
	// 注意：这里显式指定了 select 字段，确保与 TaskWithMaterial 结构体对应
	selectQuery := fmt.Sprintf(`
		SELECT t.*, 
		       COALESCE(m.name, '[未知物料]') as material_name, 
		       m.spec as material_spec 
		%s 
		ORDER BY t.created_at DESC 
		LIMIT ? OFFSET ?`, query.String())

	args = append(args, pageSize, (page-1)*pageSize)

	var resp []*TaskWithMaterial
	err = m.conn.QueryRowsCtx(ctx, &resp, selectQuery, args...)
	if err != nil {
		return nil, 0, err
	}

	return resp, total, nil
}

// GetShiftStats 班次统计实现
func (m *customProductionTasksModel) GetShiftStats(ctx context.Context) ([]*ShiftStatItem, error) {
	query := `
		SELECT 
			shift_type,
			COUNT(id) AS total_count,
			COALESCE(SUM(plan_quantity * unit_price), 0) AS total_amount,
			SUM(CASE WHEN status = 1 THEN 1 ELSE 0 END) AS unfinished_count
		FROM production_tasks
		GROUP BY shift_type
	`
	var resp []*ShiftStatItem
	err := m.conn.QueryRowsCtx(ctx, &resp, query)
	return resp, err
}
