-- 0006_invigilator_hall_assignments.up.sql
CREATE TABLE IF NOT EXISTS invigilator_hall_assignments (
    id                  BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    examination_id      BIGINT UNSIGNED NOT NULL,
    hall_id             BIGINT UNSIGNED NOT NULL,
    invigilator_user_id BIGINT UNSIGNED NOT NULL,
    status              CHAR(1)         NOT NULL DEFAULT '1',
    created_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at          DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    active_exam_id      BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN status = '1' THEN examination_id ELSE NULL END) STORED,
    active_hall_id      BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN status = '1' THEN hall_id ELSE NULL END) STORED,
    active_invigilator  BIGINT UNSIGNED GENERATED ALWAYS AS (CASE WHEN status = '1' THEN invigilator_user_id ELSE NULL END) STORED,
    PRIMARY KEY (id),
    UNIQUE KEY uq_assignment_active (active_exam_id, active_hall_id, active_invigilator),
    KEY idx_assign_exam_status (examination_id, status),
    KEY idx_assign_invigilator_status (invigilator_user_id, status),
    CONSTRAINT fk_assign_exam FOREIGN KEY (examination_id) REFERENCES examinations (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_assign_hall FOREIGN KEY (hall_id) REFERENCES exam_halls (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT fk_assign_invigilator FOREIGN KEY (invigilator_user_id) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT chk_assign_status CHECK (status IN ('0', '1'))
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
