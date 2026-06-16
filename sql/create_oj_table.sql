SET NAMES utf8mb4;  -- connection character set
SET FOREIGN_KEY_CHECKS = 0; -- ignore sequence of adding tables

DROP TABLE IF EXISTS `user`;
CREATE TABLE
    `db_oj`.`user` (
        `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
        `github_id` bigint UNSIGNED NULL DEFAULT NULL,
        `github_url` varchar(255) NULL DEFAULT NULL,
        `name` varchar(64) NULL DEFAULT NULL COMMENT 'username',
        `password` varchar(64) NULL DEFAULT NULL,
        `phone` varchar(20) NULL DEFAULT NULL,
        `email` varchar(128) NULL DEFAULT NULL,
        `is_admin` tinyint (1) NULL DEFAULT NULL COMMENT 'if_admin',
        `avatar` varchar(255) NULL DEFAULT NULL,
        `pass_num` int DEFAULT 0,
        `submit_num` int DEFAULT 0,
        `create_at` timestamp NULL DEFAULT NULL,
        `update_at` timestamp NULL DEFAULT NULL,
        `delete_at` timestamp NULL DEFAULT NULL,
        PRIMARY KEY (`id`)
    ) ENGINE=InnoDB AUTO_INCREMENT=16 DEFAULT CHARSET=utf8;


DROP TABLE IF EXISTS `problem`;
CREATE TABLE
    `db_oj`.`problem` (
        `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
        `title` varchar(256) NULL DEFAULT NULL COMMENT 'username',
        `content` text NULL DEFAULT NULL,
        `max_runtime` int DEFAULT 0,
        `max_mem` int DEFAULT 0,
        `pass_num` int DEFAULT 0,
        `submit_num` int DEFAULT 0,
        `create_at` timestamp NULL DEFAULT NULL,
        `update_at` timestamp NULL DEFAULT NULL,
        `delete_at` timestamp NULL DEFAULT NULL,
        PRIMARY KEY (`id`)
    ) ENGINE=InnoDB AUTO_INCREMENT=16 DEFAULT CHARSET=utf8;


DROP TABLE IF EXISTS `problem_category`;
CREATE TABLE
    `db_oj`.`problem_category` (
        `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
        `problem_id` bigint UNSIGNED DEFAULT '0',
        `category_id` bigint DEFAULT '0',
        `create_at` timestamp NULL DEFAULT NULL,
        `update_at` timestamp NULL DEFAULT NULL,
        `delete_at` timestamp NULL DEFAULT NULL,
    PRIMARY KEY (`id`)
    ) ENGINE=InnoDB AUTO_INCREMENT=16 DEFAULT CHARSET=utf8;



DROP TABLE IF EXISTS `category`;
CREATE TABLE
    `db_oj`.`category` (
        `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
        `name` varchar(128) NULL DEFAULT NULL COMMENT 'username',
        `parent_id` bigint UNSIGNED DEFAULT '0',
        `create_at` timestamp NULL DEFAULT NULL,
        `update_at` timestamp NULL DEFAULT NULL,
        `delete_at` timestamp NULL DEFAULT NULL,
        PRIMARY KEY (`id`)
    ) ENGINE=InnoDB AUTO_INCREMENT=16 DEFAULT CHARSET=utf8;

DROP TABLE IF EXISTS `submit`;
CREATE TABLE
    `db_oj`.`submit` (
        `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
        `user_id` bigint UNSIGNED DEFAULT '0',
        `problem_id` bigint UNSIGNED DEFAULT '0',
        `runtime` int DEFAULT 0,
        `mem` int DEFAULT 0,
        `path` varchar(255) DEFAULT NULL COMMENT 'code path',
        `status` tinyint(1) DEFAULT '-1' COMMENT '【-1-untest，1-correct，2-wrong，3-overtime，4-overflow',
        `create_at` timestamp NULL DEFAULT NULL,
        `update_at` timestamp NULL DEFAULT NULL,
        `delete_at` timestamp NULL DEFAULT NULL,
        PRIMARY KEY (`id`)
    ) ENGINE=InnoDB AUTO_INCREMENT=16 DEFAULT CHARSET=utf8;

DROP TABLE IF EXISTS `test_case`;
CREATE TABLE
    `db_oj`.`test_case` (
        `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
        `problem_id` bigint UNSIGNED DEFAULT '0',
        `input` text DEFAULT NULL,
        `output` text DEFAULT NULL,
        `create_at` timestamp NULL DEFAULT NULL,
        `update_at` timestamp NULL DEFAULT NULL,
        `delete_at` timestamp NULL DEFAULT NULL,
        PRIMARY KEY (`id`)
    ) ENGINE=InnoDB AUTO_INCREMENT=16 DEFAULT CHARSET=utf8;