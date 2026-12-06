-- 0005_exam_seat_allocations.up.sql
-- Invariants:
--   * one active seat per student per examination
--   * one active student per (examination, hall, seat_label)
-- Generated nullable columns enforce these only for active allocations, so a
-- soft-deleted allocation immediately frees its student and seat.
CREATE TABLE IF NOT EXISTS exam_seat_allocations (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    examination_id  BIGINT UNSIGNED NOT NULL,
    user_id         BIGINT UNSIGNED NOT NULL,
    hall_id         BIGINT UNSIGNED NOT NULL,
    seat_label      VARCHAR(32)     NOT NULL,
    status          CHAR(1)         NOT NULL DEFAULT '1',
    created_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    active_exam_id  BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN status = '1' THEN examination_id ELSE NULL END) STORED,
    active_user_id  BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN status = '1' THEN user_id ELSE NULL END) STORED,
    active_hall_id  BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN status = '1' THEN hall_id ELSE NULL END) STORED,
    active_seat     VARCHAR(32)     GENERATED ALWAYS AS (CASE WHEN status = '1' THEN seat_label ELSE NULL END) STORED,
    PRIMARY KEY (id),
    UNIQUE KEY uq_alloc_active_student (active_exam_id, active_user_id),
    UNIQUE KEY uq_alloc_active_seat (active_exam_id, active_hall_id, active_seat),
    KEY idx_alloc_exam_status (examination_id, status),
    KEY idx_alloc_hall_status (hall_id, status),
    KEY idx_alloc_user_status (user_id, status),
    CONSTRAINT fk_alloc_exam FOREIGN KEY (examination_id) REFERENCES examinations (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_alloc_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_alloc_hall FOREIGN KEY (hall_id) REFERENCES exam_halls (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT chk_alloc_status CHECK (status IN ('0', '1'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
