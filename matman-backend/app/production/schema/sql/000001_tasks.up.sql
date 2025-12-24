CREATE TABLE `production_tasks` (
                                    `id` BIGINT UNSIGNED AUTO_INCREMENT,
                                    `task_no` VARCHAR(50) NOT NULL UNIQUE COMMENT '任务编号，如 TASK-2025-0001',
                                    `material_code` VARCHAR(100) NOT NULL COMMENT '关联物料编码，关联 materials.code',
                                    `plan_quantity` INT NOT NULL DEFAULT 0 COMMENT '计划生产数量',
                                    `unit_price` BIGINT NOT NULL DEFAULT 0 COMMENT '生产单价 (单位: 分)，记录创建时的快照价格',

                                    `shift_type` TINYINT NOT NULL DEFAULT 0 COMMENT '所属班次 (1:早班, 2:中班, 3:晚班)',
                                    `status` TINYINT NOT NULL DEFAULT 1 COMMENT '任务状态 (1:待生产/进行中, 2:已完成)',

                                    `start_time` DATETIME NULL COMMENT '起始时间 (指派时设定)',
                                    `end_time` DATETIME NULL COMMENT '结束时间 (完成时设定)',

                                    `created_at` DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) COMMENT '创建时间',
                                    `updated_at` DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6) COMMENT '更新时间',

                                    PRIMARY KEY (`id`),
                                    KEY `idx_material_code` (`material_code`),
                                    KEY `idx_shift_status` (`shift_type`, `status`),
                                    KEY `idx_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='生产任务表';