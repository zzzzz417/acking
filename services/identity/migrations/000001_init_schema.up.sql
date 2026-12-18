
CREATE TABLE user(
    `id` BIGINT NOT NULL ,
    `email` VARCHAR(256) NOT NULL ,
    `user_name` VARCHAR(32) NOT NULL ,
    `password_hash` VARCHAR(256) NOT NULL ,
    `created_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    `updated_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    `deleted_at` TIMESTAMP(3) NULL,
    `status` TINYINT DEFAULT 1 NOT NULL COMMENT '1: active, 2: disable',
    `role` TINYINT DEFAULT 2 NOT NULL COMMENT '1: root_admin, 2: simple_user, 3: admin',
    `tokens_version` BIGINT DEFAULT 1 NOT NULL ,

    PRIMARY KEY (`id`),
    UNIQUE KEY uk_email (`email`),
    KEY idx_user_name (`user_name`),
    KEY idx_role (`role`),
    KEY idx_status (`status`),
    CONSTRAINT check_user_status CHECK (`status` IN (1, 2)),
    CONSTRAINT check_user_role CHECK (`role` IN (1, 2, 3)),
    CONSTRAINT check_tokens_version CHECK (`tokens_version` >= 1)
)ENGINE=InnoDB CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE client(
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `client_id` VARCHAR(64) NOT NULL ,
    `client_secret_hash` VARCHAR(64) NOT NULL ,
    `created_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    `updated_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    `deleted_at` TIMESTAMP(3) NULL,
    `status` TINYINT DEFAULT 1 NOT NULL COMMENT '1: active, 2: disable',
    PRIMARY KEY (`id`),
    UNIQUE KEY uk_client_id (`client_id`),
    KEY idx_status (`status`),
    CONSTRAINT check_client_status CHECK (`status` IN (1, 2))
)ENGINE=InnoDB CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE client_redirect_uri(
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `client_id` VARCHAR(64) NOT NULL COMMENT '与 client 表的 client_id 对应',
    `client_record_id` BIGINT NOT NULL  COMMENT '外键 `client`.`id`',
    `redirect_uri` VARCHAR(256) NOT NULL ,
    `access_token_expire_sec` INT DEFAULT 600 NOT NULL COMMENT 'default 10 mins',
    `refresh_token_expire_sec` INT DEFAULT 604800 NOT NULL COMMENT 'default 7 days',
    `created_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    `updated_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    `deleted_at` TIMESTAMP(3) NULL,
    `status` TINYINT DEFAULT 1 NOT NULL COMMENT '1: active, 2: disable',
    PRIMARY KEY (`id`),
    KEY idx_client_record_id (`client_record_id`),
    UNIQUE KEY uk_client_uri (`client_record_id`, `redirect_uri`),
    KEY idx_client_id_uri (`client_id`, `redirect_uri`, `status`),
    CONSTRAINT fk_client_id FOREIGN KEY (`client_record_id`)
        REFERENCES `client`(`id`)
        ON DELETE CASCADE
        ON UPDATE CASCADE,
    CONSTRAINT check_redirect_uri_status CHECK (`status` IN (1, 2)),
    CONSTRAINT check_access_token_expire_sec CHECK (`access_token_expire_sec` > 0),
    CONSTRAINT check_refresh_token_expire_sec CHECK (`refresh_token_expire_sec` > 0)
)ENGINE=InnoDB CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;



