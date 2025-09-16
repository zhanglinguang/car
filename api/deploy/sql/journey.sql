CREATE TABLE `journey` (
                           `id` bigint unsigned NOT NULL AUTO_INCREMENT COMMENT '主键ID',
                           `type` varchar(50) NOT NULL DEFAULT '' COMMENT '类型: personFindCar、carFindPerson等',
                           `avatar` varchar(255) NOT NULL DEFAULT '' COMMENT '发布人头像URL',
                           `username` varchar(100) NOT NULL DEFAULT '' COMMENT '发布人昵称',
                           `departure` varchar(100) NOT NULL DEFAULT '' COMMENT '出发地',
                           `destination` varchar(100) NOT NULL DEFAULT '' COMMENT '目的地',
                           `departure_time` datetime DEFAULT NULL COMMENT '出发时间',
                           `seats` int DEFAULT '0' COMMENT '可用座位数',
                           `remark` text NOT NULL COMMENT '备注',
                           `views` int DEFAULT '0' COMMENT '浏览次数',
                           `del_state` int DEFAULT '0' COMMENT '是否删除',
                           `user_id` bigint NOT NULL,
                           `created_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
                           `updated_at` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
                           PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=7 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='拼车行程表';