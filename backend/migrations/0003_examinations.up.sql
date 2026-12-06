-- 0003_examinations.up.sql
-- Examination workflow state is always set by the backend action endpoints.
CREATE TABLE IF NOT EXISTS examinations (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    course_code VARCHAR(20)     NOT NULL,
    course_name VARCHAR(200)    NOT NULL,
    exam_date   DATE            NOT NULL,
    start_time  TIME            NOT NULL,
    end_time    TIME            NOT NULL,
    exam_status ENUM('draft', 'allocated', 'published', 'cancelled') NOT NULL DEFAULT 'draft',
    created_by  BIGINT UNSIGNED NOT NULL,
    status      CHAR(1)         NOT NULL DEFAULT '1',
    created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_exams_owner_status (created_by, status),
    KEY idx_exams_date (exam_date),
    KEY idx_exams_workflow (exam_status, status),
    CONSTRAINT fk_exams_created_by FOREIGN KEY (created_by) REFERENCES users (id) ON DELETE RESTRICT ON UPDATE RESTRICT,
    CONSTRAINT chk_exams_status CHECK (status IN ('0', '1')),
    CONSTRAINT chk_exams_workflow CHECK (exam_status IN ('draft', 'allocated', 'published', 'cancelled')),
    CONSTRAINT chk_exams_time_order CHECK (end_time > start_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
