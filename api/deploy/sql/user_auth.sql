CREATE TABLE `user_auth` (
                             `id` bigint NOT NULL AUTO_INCREMENT,
                             `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
                             `updated_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                             `deleted_at` datetime DEFAULT NULL,
                             `del_state` tinyint DEFAULT '0',
                             `version` bigint DEFAULT '0' COMMENT '版本号',
                             `user_id` bigint DEFAULT '0',
                             `auth_key` varchar(64) DEFAULT '' COMMENT '平台唯一id',
                             `auth_type` varchar(12) DEFAULT '' COMMENT '平台类型',
                             PRIMARY KEY (`id`),
                             UNIQUE KEY `idx_userId_key` (`user_id`,`auth_type`),
                             UNIQUE KEY `idx_type_key` (`auth_type`,`auth_key`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='用户授权表';