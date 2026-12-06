-- 0004_exam_candidates.up.sql
-- A candidate is a student reference. The unique indexes below only consider
-- active rows (status='1'), which allows deleted candidates to be re-added.
CREATE TABLE IF NOT EXISTS exam_candidates (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    examination_id  BIGINT UNSIGNED NOT NULL,
    user_id         BIGINT UNSIGNED NOT NULL,
    dept            VARCHAR(120)    NOT NULL,
    register_no     VARCHAR(64)     NOT NULL,
    status          CHAR(1)         NOT NULL DEFAULT '1',
    created_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    active_exam_id  BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN status = '1' THEN examination_id ELSE NULL END) STORED,
    active_user_id  BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN status = '1' THEN user_id ELSE NULL END) STORED,
    active_register VARCHAR(64)     GENERATED ALWAYS AS (CASE WHEN status = '1' THEN register_no ELSE NULL END) STORED,
    PRIMARY KEY (id),
    UNIQUE KEY uq_candidates_active_student (active_exam_id, active_user_id),
    UNIQUE KEY uq_candidates_active_register (active_exam_id, active_register),
    KEY idx_candidates_exam_status (examination_id, status),
    KEY idx_candidates_user_status (user_id, status),
    CONSTRAINT fk_candidates_exam FOREIGN KEY (examination_id) REFERENCES examinations (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_candidates_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT chk_candidates_status CHECK (status IN ('0', '1'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
