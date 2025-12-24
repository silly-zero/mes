package main

import (
    "context"
    "fmt"
    "os"
    "time"

    "github.com/zeromicro/go-zero/core/conf"
    "github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ProductionConfig struct {
    Database struct {
        DataSource string
    }
}

// go run scripts/seed_production.go -f app/production/api/etc/production.yaml
func main() {
    cfgFile := "app/production/api/etc/production.yaml"
    if len(os.Args) >= 3 && os.Args[1] == "-f" {
        cfgFile = os.Args[2]
    }

    var cfg ProductionConfig
    conf.MustLoad(cfgFile, &cfg)

    conn := sqlx.NewMysql(cfg.Database.DataSource)
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    // create table if not exists
    createSQL := `CREATE TABLE IF NOT EXISTS production_tasks (
        id BIGINT UNSIGNED AUTO_INCREMENT,
        task_no VARCHAR(50) NOT NULL UNIQUE,
        material_code VARCHAR(100) NOT NULL,
        plan_quantity INT NOT NULL DEFAULT 0,
        unit_price BIGINT NOT NULL DEFAULT 0,
        shift_type TINYINT NOT NULL DEFAULT 0,
        status TINYINT NOT NULL DEFAULT 1,
        start_time DATETIME NULL,
        end_time DATETIME NULL,
        created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
        updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
        PRIMARY KEY (id),
        KEY idx_material_code (material_code),
        KEY idx_shift_status (shift_type, status),
        KEY idx_created_at (created_at)
    ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`

    if _, err := conn.ExecCtx(ctx, createSQL); err != nil {
        panic(err)
    }

    // seed sample tasks (idempotent via INSERT IGNORE)
    seedSQL := `INSERT IGNORE INTO production_tasks
        (task_no, material_code, plan_quantity, unit_price, shift_type, status, start_time, end_time)
        VALUES
        ('T20251129-001','M003',100,120000,1,1,NULL,NULL),
        ('T20251129-002','M002',1000,8,2,2,'2025-11-29 13:00:00','2025-11-29 17:30:00');`

    if _, err := conn.ExecCtx(ctx, seedSQL); err != nil {
        panic(err)
    }

    fmt.Println("production_tasks table ready, sample tasks inserted.")
}
