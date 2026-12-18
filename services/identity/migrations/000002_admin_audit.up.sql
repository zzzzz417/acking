CREATE TABLE admin_audit_log (
    `id` BIGINT NOT NULL AUTO_INCREMENT,
    `actor_user_id` BIGINT NOT NULL,
    `action` VARCHAR(64) NOT NULL,
    `target` VARCHAR(128) NOT NULL,
    `before_json` JSON NULL,
    `after_json` JSON NULL,
    `trace_id` VARCHAR(64) NOT NULL DEFAULT '',
    `created_at` TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (`id`),
    KEY `idx_admin_audit_actor_created` (`actor_user_id`, `created_at`),
    KEY `idx_admin_audit_target_created` (`target`, `created_at`),
    KEY `idx_admin_audit_action_created` (`action`, `created_at`)
) ENGINE=InnoDB CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
