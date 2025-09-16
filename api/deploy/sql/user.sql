CREATE TABLE `user` (
                        `id` bigint unsigned NOT NULL AUTO_INCREMENT,
                        `mobile` varchar(255) DEFAULT '' COMMENT '手机号',
                        `password` varchar(255) DEFAULT '' COMMENT '密码',
                        `del_state` tinyint DEFAULT '0' COMMENT '是否删除',
                        `version` int DEFAULT '0' COMMENT '版本号',
                        `nickname` varchar(255) DEFAULT '' COMMENT '昵称',
                        `sex` tinyint DEFAULT '1' COMMENT '性别:男（1），女（2）',
                        `avatar` varchar(500) DEFAULT '' COMMENT '图像',
                        `created_at` datetime DEFAULT CURRENT_TIMESTAMP,
                        `updated_at` datetime DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
                        `deleted_at` datetime DEFAULT NULL,
                        PRIMARY KEY (`id`)
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci;