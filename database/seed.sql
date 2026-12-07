-- CoE Examination Seating Portal - deterministic development seed data
-- Import after database/schema.sql:
--   mysql -u root -p coe_seating < database/seed.sql
-- All seeded accounts use password: Password@123
-- 3 admins, 15 students, 2 invigilators, 4 halls, 3 exams, 27 candidates,
-- 12 published allocations and 2 invigilator assignments.
-- Dates are relative to when the Go seeder ran; this dump is a snapshot.

/*!40101 SET @OLD_CHARACTER_SET_CLIENT=@@CHARACTER_SET_CLIENT */;
/*!40101 SET @OLD_CHARACTER_SET_RESULTS=@@CHARACTER_SET_RESULTS */;
/*!40101 SET @OLD_COLLATION_CONNECTION=@@COLLATION_CONNECTION */;
/*!50503 SET NAMES utf8mb4 */;
/*!40103 SET @OLD_TIME_ZONE=@@TIME_ZONE */;
/*!40103 SET TIME_ZONE='+00:00' */;
/*!40014 SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0 */;
/*!40014 SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0 */;
/*!40101 SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO' */;
/*!40111 SET @OLD_SQL_NOTES=@@SQL_NOTES, SQL_NOTES=0 */;

INSERT INTO `audit_logs` (`id`, `actor_user_id`, `action`, `entity_type`, `entity_id`, `details`, `created_at`) VALUES (1,1,'hall.created','hall',1,'{\"name\": \"Hall A\", \"block\": \"Block A\"}','2026-12-05 09:58:21.964');
INSERT INTO `audit_logs` (`id`, `actor_user_id`, `action`, `entity_type`, `entity_id`, `details`, `created_at`) VALUES (2,1,'exam.created','examination',1,'{\"course_code\": \"CS301\"}','2026-12-05 21:58:21.964');
INSERT INTO `audit_logs` (`id`, `actor_user_id`, `action`, `entity_type`, `entity_id`, `details`, `created_at`) VALUES (3,1,'candidates.added','examination',1,'{\"count\": 15}','2026-12-06 03:58:21.964');
INSERT INTO `audit_logs` (`id`, `actor_user_id`, `action`, `entity_type`, `entity_id`, `details`, `created_at`) VALUES (4,1,'allocation.generated','examination',2,'{\"allocated_count\": 12, \"candidate_count\": 12}','2026-12-06 09:58:21.964');
INSERT INTO `audit_logs` (`id`, `actor_user_id`, `action`, `entity_type`, `entity_id`, `details`, `created_at`) VALUES (5,1,'exam.published','examination',2,'{\"course_code\": \"CS302\"}','2026-12-06 13:58:21.964');

INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (1,1,6,'CSE','IECC-CSE-2023-001','1','2026-12-07 09:58:21.555','2026-12-07 09:58:21.555');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (2,1,7,'CSE','IECC-CSE-2023-002','1','2026-12-07 09:58:21.559','2026-12-07 09:58:21.559');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (3,1,8,'ECE','IECC-ECE-2023-003','1','2026-12-07 09:58:21.564','2026-12-07 09:58:21.564');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (4,1,9,'EEE','IECC-EEE-2023-004','1','2026-12-07 09:58:21.596','2026-12-07 09:58:21.596');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (5,1,10,'MECH','IECC-MEC-2023-005','1','2026-12-07 09:58:21.616','2026-12-07 09:58:21.616');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (6,1,11,'CSE','IECC-CSE-2023-006','1','2026-12-07 09:58:21.633','2026-12-07 09:58:21.633');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (7,1,12,'ECE','IECC-ECE-2023-007','1','2026-12-07 09:58:21.738','2026-12-07 09:58:21.738');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (8,1,13,'CIVIL','IECC-CIV-2023-008','1','2026-12-07 09:58:21.779','2026-12-07 09:58:21.779');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (9,1,14,'CSE','IECC-CSE-2023-009','1','2026-12-07 09:58:21.802','2026-12-07 09:58:21.802');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (10,1,15,'EEE','IECC-EEE-2023-010','1','2026-12-07 09:58:21.806','2026-12-07 09:58:21.806');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (11,1,16,'MECH','IECC-MEC-2023-011','1','2026-12-07 09:58:21.841','2026-12-07 09:58:21.841');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (12,1,17,'CSE','IECC-CSE-2023-012','1','2026-12-07 09:58:21.845','2026-12-07 09:58:21.845');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (13,1,18,'ECE','IECC-ECE-2023-013','1','2026-12-07 09:58:21.849','2026-12-07 09:58:21.849');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (14,1,19,'CIVIL','IECC-CIV-2023-014','1','2026-12-07 09:58:21.854','2026-12-07 09:58:21.854');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (15,1,20,'CSE','IECC-CSE-2023-015','1','2026-12-07 09:58:21.858','2026-12-07 09:58:21.858');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (16,2,6,'CSE','IECC-CSE-2023-001','1','2026-12-07 09:58:21.862','2026-12-07 09:58:21.862');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (17,2,7,'CSE','IECC-CSE-2023-002','1','2026-12-07 09:58:21.866','2026-12-07 09:58:21.866');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (18,2,8,'ECE','IECC-ECE-2023-003','1','2026-12-07 09:58:21.870','2026-12-07 09:58:21.870');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (19,2,9,'EEE','IECC-EEE-2023-004','1','2026-12-07 09:58:21.874','2026-12-07 09:58:21.874');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (20,2,10,'MECH','IECC-MEC-2023-005','1','2026-12-07 09:58:21.878','2026-12-07 09:58:21.878');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (21,2,11,'CSE','IECC-CSE-2023-006','1','2026-12-07 09:58:21.882','2026-12-07 09:58:21.882');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (22,2,12,'ECE','IECC-ECE-2023-007','1','2026-12-07 09:58:21.886','2026-12-07 09:58:21.886');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (23,2,13,'CIVIL','IECC-CIV-2023-008','1','2026-12-07 09:58:21.890','2026-12-07 09:58:21.890');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (24,2,14,'CSE','IECC-CSE-2023-009','1','2026-12-07 09:58:21.894','2026-12-07 09:58:21.894');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (25,2,15,'EEE','IECC-EEE-2023-010','1','2026-12-07 09:58:21.898','2026-12-07 09:58:21.898');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (26,2,16,'MECH','IECC-MEC-2023-011','1','2026-12-07 09:58:21.900','2026-12-07 09:58:21.900');
INSERT INTO `exam_candidates` (`id`, `examination_id`, `user_id`, `dept`, `register_no`, `status`, `created_at`, `updated_at`) VALUES (27,2,17,'CSE','IECC-CSE-2023-012','1','2026-12-07 09:58:21.906','2026-12-07 09:58:21.906');

INSERT INTO `exam_halls` (`id`, `name`, `block`, `capacity`, `rows`, `seats_per_row`, `created_by`, `status`, `created_at`, `updated_at`) VALUES (1,'Hall A','Block A',60,6,10,1,'1','2026-12-07 09:58:21.513','2026-12-07 09:58:21.513');
INSERT INTO `exam_halls` (`id`, `name`, `block`, `capacity`, `rows`, `seats_per_row`, `created_by`, `status`, `created_at`, `updated_at`) VALUES (2,'Hall B','Block B',40,5,8,1,'1','2026-12-07 09:58:21.518','2026-12-07 09:58:21.518');
INSERT INTO `exam_halls` (`id`, `name`, `block`, `capacity`, `rows`, `seats_per_row`, `created_by`, `status`, `created_at`, `updated_at`) VALUES (3,'Hall C','Block C',32,4,8,1,'1','2026-12-07 09:58:21.524','2026-12-07 09:58:21.524');
INSERT INTO `exam_halls` (`id`, `name`, `block`, `capacity`, `rows`, `seats_per_row`, `created_by`, `status`, `created_at`, `updated_at`) VALUES (4,'Hall D','Block D',30,5,6,2,'1','2026-12-07 09:58:21.528','2026-12-07 09:58:21.528');

INSERT INTO `exam_seat_allocations` (`id`, `examination_id`, `user_id`, `hall_id`, `seat_label`, `status`, `created_at`, `updated_at`) VALUES (1,2,13,1,'A-R01-S01','1','2026-12-07 09:58:21.915','2026-12-07 09:58:21.915');
INSERT INTO `exam_seat_allocations` (`id`, `examination_id`, `user_id`, `hall_id`, `seat_label`, `status`, `created_at`, `updated_at`) VALUES (2,2,6,1,'A-R01-S02','1','2026-12-07 09:58:21.917','2026-12-07 09:58:21.917');
INSERT INTO `exam_seat_allocations` (`id`, `examination_id`, `user_id`, `hall_id`, `seat_label`, `status`, `created_at`, `updated_at`) VALUES (3,2,7,1,'A-R01-S03','1','2026-12-07 09:58:21.920','2026-12-07 09:58:21.920');
INSERT INTO `exam_seat_allocations` (`id`, `examination_id`, `user_id`, `hall_id`, `seat_label`, `status`, `created_at`, `updated_at`) VALUES (4,2,11,1,'A-R01-S04','1','2026-12-07 09:58:21.923','2026-12-07 09:58:21.923');
INSERT INTO `exam_seat_allocations` (`id`, `examination_id`, `user_id`, `hall_id`, `seat_label`, `status`, `created_at`, `updated_at`) VALUES (5,2,14,1,'A-R01-S05','1','2026-12-07 09:58:21.926','2026-12-07 09:58:21.926');
INSERT INTO `exam_seat_allocations` (`id`, `examination_id`, `user_id`, `hall_id`, `seat_label`, `status`, `created_at`, `updated_at`) VALUES (6,2,17,1,'A-R01-S06','1','2026-12-07 09:58:21.928','2026-12-07 09:58:21.928');
INSERT INTO `exam_seat_allocations` (`id`, `examination_id`, `user_id`, `hall_id`, `seat_label`, `status`, `created_at`, `updated_at`) VALUES (7,2,8,1,'A-R01-S07','1','2026-12-07 09:58:21.930','2026-12-07 09:58:21.930');
INSERT INTO `exam_seat_allocations` (`id`, `examination_id`, `user_id`, `hall_id`, `seat_label`, `status`, `created_at`, `updated_at`) VALUES (8,2,12,1,'A-R01-S08','1','2026-12-07 09:58:21.932','2026-12-07 09:58:21.932');
INSERT INTO `exam_seat_allocations` (`id`, `examination_id`, `user_id`, `hall_id`, `seat_label`, `status`, `created_at`, `updated_at`) VALUES (9,2,9,1,'A-R01-S09','1','2026-12-07 09:58:21.934','2026-12-07 09:58:21.934');
INSERT INTO `exam_seat_allocations` (`id`, `examination_id`, `user_id`, `hall_id`, `seat_label`, `status`, `created_at`, `updated_at`) VALUES (10,2,15,1,'A-R01-S10','1','2026-12-07 09:58:21.938','2026-12-07 09:58:21.938');
INSERT INTO `exam_seat_allocations` (`id`, `examination_id`, `user_id`, `hall_id`, `seat_label`, `status`, `created_at`, `updated_at`) VALUES (11,2,10,2,'B-R01-S01','1','2026-12-07 09:58:21.940','2026-12-07 09:58:21.940');
INSERT INTO `exam_seat_allocations` (`id`, `examination_id`, `user_id`, `hall_id`, `seat_label`, `status`, `created_at`, `updated_at`) VALUES (12,2,16,2,'B-R01-S02','1','2026-12-07 09:58:21.943','2026-12-07 09:58:21.943');

INSERT INTO `examinations` (`id`, `course_code`, `course_name`, `exam_date`, `start_time`, `end_time`, `exam_status`, `created_by`, `status`, `created_at`, `updated_at`) VALUES (1,'CS301','Data Structures','2026-12-14','09:00:00','12:00:00','draft',1,'1','2026-12-07 09:58:21.538','2026-12-07 09:58:21.538');
INSERT INTO `examinations` (`id`, `course_code`, `course_name`, `exam_date`, `start_time`, `end_time`, `exam_status`, `created_by`, `status`, `created_at`, `updated_at`) VALUES (2,'CS302','Operating Systems','2026-12-17','09:00:00','12:00:00','published',1,'1','2026-12-07 09:58:21.542','2026-12-07 09:58:21.947');
INSERT INTO `examinations` (`id`, `course_code`, `course_name`, `exam_date`, `start_time`, `end_time`, `exam_status`, `created_by`, `status`, `created_at`, `updated_at`) VALUES (3,'EC201','Digital Electronics','2026-12-15','14:00:00','16:00:00','draft',2,'1','2026-12-07 09:58:21.548','2026-12-07 09:58:21.548');

INSERT INTO `invigilator_hall_assignments` (`id`, `examination_id`, `hall_id`, `invigilator_user_id`, `status`, `created_at`, `updated_at`) VALUES (1,2,1,4,'1','2026-12-07 09:58:21.952','2026-12-07 09:58:21.952');
INSERT INTO `invigilator_hall_assignments` (`id`, `examination_id`, `hall_id`, `invigilator_user_id`, `status`, `created_at`, `updated_at`) VALUES (2,2,2,5,'1','2026-12-07 09:58:21.959','2026-12-07 09:58:21.959');

INSERT INTO `schema_migrations` (`version`, `applied_at`) VALUES ('0001_users','2026-12-07 09:58:20.667');
INSERT INTO `schema_migrations` (`version`, `applied_at`) VALUES ('0002_exam_halls','2026-12-07 09:58:20.752');
INSERT INTO `schema_migrations` (`version`, `applied_at`) VALUES ('0003_examinations','2026-12-07 09:58:20.848');
INSERT INTO `schema_migrations` (`version`, `applied_at`) VALUES ('0004_exam_candidates','2026-12-07 09:58:20.930');
INSERT INTO `schema_migrations` (`version`, `applied_at`) VALUES ('0005_exam_seat_allocations','2026-12-07 09:58:21.048');
INSERT INTO `schema_migrations` (`version`, `applied_at`) VALUES ('0006_invigilator_hall_assignments','2026-12-07 09:58:21.171');
INSERT INTO `schema_migrations` (`version`, `applied_at`) VALUES ('0007_audit_logs','2026-12-07 09:58:21.268');

INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (1,'Dr. Ananya Rao','ananya.rao@iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','coe_admin','1','2026-12-07 09:58:21.410','2026-12-07 09:58:21.410');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (2,'Prof. Vikram Menon','vikram.menon@iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','coe_admin','1','2026-12-07 09:58:21.416','2026-12-07 09:58:21.416');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (3,'Dr. Meera Iyer','meera.iyer@iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','coe_admin','1','2026-12-07 09:58:21.422','2026-12-07 09:58:21.422');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (4,'Suresh Kumar','suresh.kumar@iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','invigilator','1','2026-12-07 09:58:21.426','2026-12-07 09:58:21.426');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (5,'Lakshmi Nair','lakshmi.nair@iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','invigilator','1','2026-12-07 09:58:21.431','2026-12-07 09:58:21.431');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (6,'Aarav Sharma','aarav.sharma@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.435','2026-12-07 09:58:21.435');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (7,'Diya Patel','diya.patel@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.441','2026-12-07 09:58:21.441');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (8,'Rohan Verma','rohan.verma@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.445','2026-12-07 09:58:21.445');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (9,'Ishita Nair','ishita.nair@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.450','2026-12-07 09:58:21.450');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (10,'Kabir Singh','kabir.singh@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.456','2026-12-07 09:58:21.456');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (11,'Ananya Gupta','ananya.gupta@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.461','2026-12-07 09:58:21.461');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (12,'Aditya Menon','aditya.menon@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.466','2026-12-07 09:58:21.466');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (13,'Sneha Reddy','sneha.reddy@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.470','2026-12-07 09:58:21.470');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (14,'Arjun Das','arjun.das@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.476','2026-12-07 09:58:21.476');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (15,'Priya Krishnan','priya.krishnan@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.480','2026-12-07 09:58:21.480');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (16,'Rahul Joshi','rahul.joshi@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.485','2026-12-07 09:58:21.485');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (17,'Nisha Pillai','nisha.pillai@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.490','2026-12-07 09:58:21.490');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (18,'Vihaan Mehta','vihaan.mehta@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.494','2026-12-07 09:58:21.494');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (19,'Tara Iyer','tara.iyer@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.499','2026-12-07 09:58:21.499');
INSERT INTO `users` (`id`, `name`, `email`, `password_hash`, `role`, `status`, `created_at`, `updated_at`) VALUES (20,'Dev Malhotra','dev.malhotra@student.iecc.edu','$2a$10$OM8GH.9D6Jv7MKDfUrUmg.ci0BB.XX/RUXwuDG1GJJ6Mdf/4ziydy','student','1','2026-12-07 09:58:21.503','2026-12-07 09:58:21.503');
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

