-- CoE Examination Seating Portal - MySQL 8 schema
-- Generated from the verified migration state (schema_migrations 0001-0007).
-- Import into an empty database:
--   mysql -u root -p coe_seating < database/schema.sql
-- Tables are created with soft-delete generated columns, partial unique indexes,
-- CHECK constraints and RESTRICT foreign keys. See docs/database-design.md.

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
DROP TABLE IF EXISTS `audit_logs`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `audit_logs` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `actor_user_id` bigint unsigned NOT NULL,
  `action` varchar(80) COLLATE utf8mb4_unicode_ci NOT NULL,
  `entity_type` varchar(40) COLLATE utf8mb4_unicode_ci NOT NULL,
  `entity_id` bigint unsigned NOT NULL,
  `details` json DEFAULT NULL,
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_audit_actor_created` (`actor_user_id`,`created_at`),
  KEY `idx_audit_entity` (`entity_type`,`entity_id`),
  KEY `idx_audit_created` (`created_at`),
  CONSTRAINT `fk_audit_actor` FOREIGN KEY (`actor_user_id`) REFERENCES `users` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE=InnoDB AUTO_INCREMENT=6 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `exam_candidates`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `exam_candidates` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `examination_id` bigint unsigned NOT NULL,
  `user_id` bigint unsigned NOT NULL,
  `dept` varchar(120) COLLATE utf8mb4_unicode_ci NOT NULL,
  `register_no` varchar(64) COLLATE utf8mb4_unicode_ci NOT NULL,
  `status` char(1) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '1',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `active_exam_id` bigint unsigned GENERATED ALWAYS AS ((case when (`status` = _utf8mb4'1') then `examination_id` else NULL end)) STORED,
  `active_user_id` bigint unsigned GENERATED ALWAYS AS ((case when (`status` = _utf8mb4'1') then `user_id` else NULL end)) STORED,
  `active_register` varchar(64) COLLATE utf8mb4_unicode_ci GENERATED ALWAYS AS ((case when (`status` = _utf8mb4'1') then `register_no` else NULL end)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_candidates_active_student` (`active_exam_id`,`active_user_id`),
  UNIQUE KEY `uq_candidates_active_register` (`active_exam_id`,`active_register`),
  KEY `idx_candidates_exam_status` (`examination_id`,`status`),
  KEY `idx_candidates_user_status` (`user_id`,`status`),
  CONSTRAINT `fk_candidates_exam` FOREIGN KEY (`examination_id`) REFERENCES `examinations` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT `fk_candidates_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT `chk_candidates_status` CHECK ((`status` in (_utf8mb4'0',_utf8mb4'1')))
) ENGINE=InnoDB AUTO_INCREMENT=28 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `exam_halls`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `exam_halls` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(120) COLLATE utf8mb4_unicode_ci NOT NULL,
  `block` varchar(120) COLLATE utf8mb4_unicode_ci NOT NULL,
  `capacity` int unsigned NOT NULL,
  `rows` int unsigned NOT NULL,
  `seats_per_row` int unsigned NOT NULL,
  `created_by` bigint unsigned NOT NULL,
  `status` char(1) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '1',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `active_owner_id` bigint unsigned GENERATED ALWAYS AS ((case when (`status` = _utf8mb4'1') then `created_by` else NULL end)) STORED,
  `active_name` varchar(120) COLLATE utf8mb4_unicode_ci GENERATED ALWAYS AS ((case when (`status` = _utf8mb4'1') then `name` else NULL end)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_halls_active_owner_name` (`active_owner_id`,`active_name`),
  KEY `idx_halls_owner_status` (`created_by`,`status`),
  CONSTRAINT `fk_halls_created_by` FOREIGN KEY (`created_by`) REFERENCES `users` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT `chk_halls_capacity` CHECK ((`capacity` > 0)),
  CONSTRAINT `chk_halls_layout` CHECK ((`capacity` = (`rows` * `seats_per_row`))),
  CONSTRAINT `chk_halls_rows` CHECK ((`rows` > 0)),
  CONSTRAINT `chk_halls_seats_per_row` CHECK ((`seats_per_row` > 0)),
  CONSTRAINT `chk_halls_status` CHECK ((`status` in (_utf8mb4'0',_utf8mb4'1')))
) ENGINE=InnoDB AUTO_INCREMENT=5 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `exam_seat_allocations`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `exam_seat_allocations` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `examination_id` bigint unsigned NOT NULL,
  `user_id` bigint unsigned NOT NULL,
  `hall_id` bigint unsigned NOT NULL,
  `seat_label` varchar(32) COLLATE utf8mb4_unicode_ci NOT NULL,
  `status` char(1) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '1',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `active_exam_id` bigint unsigned GENERATED ALWAYS AS ((case when (`status` = _utf8mb4'1') then `examination_id` else NULL end)) STORED,
  `active_user_id` bigint unsigned GENERATED ALWAYS AS ((case when (`status` = _utf8mb4'1') then `user_id` else NULL end)) STORED,
  `active_hall_id` bigint unsigned GENERATED ALWAYS AS ((case when (`status` = _utf8mb4'1') then `hall_id` else NULL end)) STORED,
  `active_seat` varchar(32) COLLATE utf8mb4_unicode_ci GENERATED ALWAYS AS ((case when (`status` = _utf8mb4'1') then `seat_label` else NULL end)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_alloc_active_student` (`active_exam_id`,`active_user_id`),
  UNIQUE KEY `uq_alloc_active_seat` (`active_exam_id`,`active_hall_id`,`active_seat`),
  KEY `idx_alloc_exam_status` (`examination_id`,`status`),
  KEY `idx_alloc_hall_status` (`hall_id`,`status`),
  KEY `idx_alloc_user_status` (`user_id`,`status`),
  CONSTRAINT `fk_alloc_exam` FOREIGN KEY (`examination_id`) REFERENCES `examinations` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT `fk_alloc_hall` FOREIGN KEY (`hall_id`) REFERENCES `exam_halls` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT `fk_alloc_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT `chk_alloc_status` CHECK ((`status` in (_utf8mb4'0',_utf8mb4'1')))
) ENGINE=InnoDB AUTO_INCREMENT=13 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `examinations`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `examinations` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `course_code` varchar(20) COLLATE utf8mb4_unicode_ci NOT NULL,
  `course_name` varchar(200) COLLATE utf8mb4_unicode_ci NOT NULL,
  `exam_date` date NOT NULL,
  `start_time` time NOT NULL,
  `end_time` time NOT NULL,
  `exam_status` enum('draft','allocated','published','cancelled') COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'draft',
  `created_by` bigint unsigned NOT NULL,
  `status` char(1) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '1',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  KEY `idx_exams_owner_status` (`created_by`,`status`),
  KEY `idx_exams_date` (`exam_date`),
  KEY `idx_exams_workflow` (`exam_status`,`status`),
  CONSTRAINT `fk_exams_created_by` FOREIGN KEY (`created_by`) REFERENCES `users` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT `chk_exams_status` CHECK ((`status` in (_utf8mb4'0',_utf8mb4'1'))),
  CONSTRAINT `chk_exams_time_order` CHECK ((`end_time` > `start_time`)),
  CONSTRAINT `chk_exams_workflow` CHECK ((`exam_status` in (_utf8mb4'draft',_utf8mb4'allocated',_utf8mb4'published',_utf8mb4'cancelled')))
) ENGINE=InnoDB AUTO_INCREMENT=4 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `invigilator_hall_assignments`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `invigilator_hall_assignments` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `examination_id` bigint unsigned NOT NULL,
  `hall_id` bigint unsigned NOT NULL,
  `invigilator_user_id` bigint unsigned NOT NULL,
  `status` char(1) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '1',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `active_exam_id` bigint unsigned GENERATED ALWAYS AS ((case when (`status` = _utf8mb4'1') then `examination_id` else NULL end)) STORED,
  `active_hall_id` bigint unsigned GENERATED ALWAYS AS ((case when (`status` = _utf8mb4'1') then `hall_id` else NULL end)) STORED,
  `active_invigilator` bigint unsigned GENERATED ALWAYS AS ((case when (`status` = _utf8mb4'1') then `invigilator_user_id` else NULL end)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_assignment_active` (`active_exam_id`,`active_hall_id`,`active_invigilator`),
  KEY `idx_assign_exam_status` (`examination_id`,`status`),
  KEY `idx_assign_invigilator_status` (`invigilator_user_id`,`status`),
  KEY `fk_assign_hall` (`hall_id`),
  CONSTRAINT `fk_assign_exam` FOREIGN KEY (`examination_id`) REFERENCES `examinations` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT `fk_assign_hall` FOREIGN KEY (`hall_id`) REFERENCES `exam_halls` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT `fk_assign_invigilator` FOREIGN KEY (`invigilator_user_id`) REFERENCES `users` (`id`) ON DELETE RESTRICT ON UPDATE RESTRICT,
  CONSTRAINT `chk_assign_status` CHECK ((`status` in (_utf8mb4'0',_utf8mb4'1')))
) ENGINE=InnoDB AUTO_INCREMENT=3 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `schema_migrations`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `schema_migrations` (
  `version` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL,
  `applied_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`version`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
DROP TABLE IF EXISTS `users`;
/*!40101 SET @saved_cs_client     = @@character_set_client */;
/*!50503 SET character_set_client = utf8mb4 */;
CREATE TABLE `users` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `name` varchar(120) COLLATE utf8mb4_unicode_ci NOT NULL,
  `email` varchar(190) COLLATE utf8mb4_unicode_ci NOT NULL,
  `password_hash` varchar(100) COLLATE utf8mb4_unicode_ci NOT NULL,
  `role` enum('coe_admin','student','invigilator') COLLATE utf8mb4_unicode_ci NOT NULL,
  `status` char(1) COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT '1',
  `created_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uq_users_email` (`email`),
  KEY `idx_users_role_status` (`role`,`status`),
  CONSTRAINT `chk_users_role` CHECK ((`role` in (_utf8mb4'coe_admin',_utf8mb4'student',_utf8mb4'invigilator'))),
  CONSTRAINT `chk_users_status` CHECK ((`status` in (_utf8mb4'0',_utf8mb4'1')))
) ENGINE=InnoDB AUTO_INCREMENT=21 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
/*!40101 SET character_set_client = @saved_cs_client */;
/*!40103 SET TIME_ZONE=@OLD_TIME_ZONE */;

/*!40101 SET SQL_MODE=@OLD_SQL_MODE */;
/*!40014 SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS */;
/*!40014 SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS */;
/*!40101 SET CHARACTER_SET_CLIENT=@OLD_CHARACTER_SET_CLIENT */;
/*!40101 SET CHARACTER_SET_RESULTS=@OLD_CHARACTER_SET_RESULTS */;
/*!40101 SET COLLATION_CONNECTION=@OLD_COLLATION_CONNECTION */;
/*!40111 SET SQL_NOTES=@OLD_SQL_NOTES */;

