-- 0002_exam_halls.up.sql
-- Halls are owned by one admin. Soft deletion is status='0'.
-- Generated nullable columns let MySQL enforce name uniqueness only for
-- active halls: multiple soft-deleted rows may share a name, and a new hall
-- can reuse a deleted hall's name.
CREATE TABLE IF NOT EXISTS exam_halls (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    name            VARCHAR(120)    NOT NULL,
    block           VARCHAR(120)    NOT NULL,
    capacity        INT UNSIGNED    NOT NULL,
    `rows`          INT UNSIGNED    NOT NULL,
    seats_per_row   INT UNSIGNED    NOT NULL,
    created_by      BIGINT UNSIGNED NOT NULL,
    status          CHAR(1)         NOT NULL DEFAULT '1',
    created_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    active_owner_id BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN status = '1' THEN created_by ELSE NULL END) STORED,
    active_name     VARCHAR(120)    GENERATED ALWAYS AS (CASE WHEN status = '1' THEN name ELSE NULL END) STORED,
    PRIMARY KEY (id),
    UNIQUE KEY uq_halls_active_owner_name (active_owner_id, active_name),
    KEY idx_halls_owner_status (created_by, status),
    CONSTRAINT fk_halls_created_by FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT chk_halls_status CHECK (status IN ('0', '1')),
    CONSTRAINT chk_halls_capacity CHECK (capacity > 0),
    CONSTRAINT chk_halls_rows CHECK (`rows` > 0),
    CONSTRAINT chk_halls_seats_per_row CHECK (seats_per_row > 0),
    CONSTRAINT chk_halls_layout CHECK (capacity = `rows` * seats_per_row)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
