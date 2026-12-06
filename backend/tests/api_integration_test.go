// Package tests contains black-box integration tests.
//
// The suite starts the real Gin router with the real GORM/MySQL repositories,
// migrations and seed data. Nothing is mocked: requests travel over HTTP to an
// httptest server, and assertions read either the JSON response or the database
// through the public API.
//
// A disposable schema is created for every run. Point the suite at a local
// MySQL 8 server with:
//
//	TEST_DB_PORT=3307 go test ./tests -v
//
// If MySQL is unreachable the suite skips with an explanatory message so the
// unit tests remain runnable on a laptop without a database.
package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"coe-seating/backend/config"
	"coe-seating/backend/database"
	"coe-seating/backend/models"
	"coe-seating/backend/repositories"
	"coe-seating/backend/routes"
	"coe-seating/backend/seed"
	"coe-seating/backend/services"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

const testDatabase = "coe_seating_integration_test"

type envelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Details json.RawMessage `json:"details"`
	} `json:"error"`
}

type loginData struct {
	Token     string            `json:"token"`
	TokenType string            `json:"token_type"`
	User      models.PublicUser `json:"user"`
}

type client struct {
	t    *testing.T
	base string
}

func (c *client) request(method, path, token string, payload any) (int, envelope) {
	c.t.Helper()
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			c.t.Fatalf("marshal request body: %v", err)
		}
		body = bytes.NewReader(encoded)
	}
	req, err := http.NewRequest(method, c.base+path, body)
	if err != nil {
		c.t.Fatalf("build request: %v", err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		c.t.Fatalf("read response: %v", err)
	}
	var env envelope
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &env); err != nil {
			c.t.Fatalf("%s %s returned non-JSON body %q: %v", method, path, raw, err)
		}
	}
	return res.StatusCode, env
}

func (c *client) data(method, path, token string, payload any, target any) int {
	c.t.Helper()
	status, env := c.request(method, path, token, payload)
	if status >= 200 && status < 300 {
		if err := json.Unmarshal(env.Data, target); err != nil {
			c.t.Fatalf("%s %s decode data (%s): %v", method, path, env.Data, err)
		}
	}
	return status
}

func mustOK(t *testing.T, status int, context string) {
	t.Helper()
	if status < 200 || status >= 300 {
		t.Fatalf("%s: expected 2xx, got %d", context, status)
	}
}

func mustStatus(t *testing.T, status, want int, context string) {
	t.Helper()
	if status != want {
		t.Fatalf("%s: expected HTTP %d, got %d", context, want, status)
	}
}

func envOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func testConfig() *config.Config {
	return &config.Config{
		AppEnv:       "test",
		Port:         "0",
		DBHost:       envOr("TEST_DB_HOST", "127.0.0.1"),
		DBPort:       envOr("TEST_DB_PORT", "3306"),
		DBUser:       envOr("TEST_DB_USER", "root"),
		DBPassword:   os.Getenv("TEST_DB_PASSWORD"),
		DBName:       testDatabase,
		JWTSecret:    "integration-test-secret-with-more-than-32-chars",
		JWTExpiry:    time.Hour,
		CORSOrigins:  []string{"http://localhost:5173"},
		LogSQL:       false,
		CookieSecure: false,
	}
}

func setup(t *testing.T) (*client, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	cfg := testConfig()

	server, err := gorm.Open(mysql.Open(cfg.ServerDSN()), &gorm.Config{})
	if err != nil {
		t.Skipf("MySQL is not reachable at %s:%s (%v); set TEST_DB_PORT to run integration tests", cfg.DBHost, cfg.DBPort, err)
	}
	if sqlDB, err := server.DB(); err == nil {
		if err := sqlDB.Ping(); err != nil {
			t.Skipf("MySQL is not reachable at %s:%s (%v); set TEST_DB_PORT to run integration tests", cfg.DBHost, cfg.DBPort, err)
		}
	}

	if err := server.Exec("DROP DATABASE IF EXISTS `" + testDatabase + "`").Error; err != nil {
		t.Fatalf("drop test database: %v", err)
	}
	if err := server.Exec("CREATE DATABASE `" + testDatabase + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci").Error; err != nil {
		t.Fatalf("create test database: %v", err)
	}
	if sqlDB, err := server.DB(); err == nil {
		_ = sqlDB.Close()
	}

	db, err := database.Connect(cfg)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
		cleanup, err := gorm.Open(mysql.Open(cfg.ServerDSN()), &gorm.Config{})
		if err == nil {
			_ = cleanup.Exec("DROP DATABASE IF EXISTS `" + testDatabase + "`").Error
			if sqlDB, err := cleanup.DB(); err == nil {
				_ = sqlDB.Close()
			}
		}
	})

	migrations := filepath.Join("..", "migrations")
	if _, err := os.Stat(migrations); err != nil {
		migrations = "migrations"
	}
	if err := database.Migrate(db, migrations); err != nil {
		t.Fatalf("run migrations: %v", err)
	}
	if err := seed.Run(db); err != nil {
		t.Fatalf("seed database: %v", err)
	}

	httpServer := httptest.NewServer(routes.New(cfg, db))
	t.Cleanup(httpServer.Close)
	return &client{t: t, base: httpServer.URL}, db
}

func login(t *testing.T, c *client, email string) loginData {
	t.Helper()
	var data loginData
	status := c.data(http.MethodPost, "/auth/login", "", map[string]string{
		"email": email, "password": seed.DemoPassword,
	}, &data)
	mustOK(t, status, "login "+email)
	if data.Token == "" || data.User.ID == 0 {
		t.Fatalf("login %s returned an empty token or user", email)
	}
	return data
}

func findExam(t *testing.T, c *client, token, code string) services.ExamView {
	t.Helper()
	var exams []services.ExamView
	mustOK(t, c.data(http.MethodGet, "/coe/exams?search="+code, token, nil, &exams), "list exams")
	for _, exam := range exams {
		if exam.CourseCode == code {
			return exam
		}
	}
	t.Fatalf("exam %s not found", code)
	return services.ExamView{}
}

func findHall(t *testing.T, c *client, token, name string) services.HallView {
	t.Helper()
	var halls []services.HallView
	mustOK(t, c.data(http.MethodGet, "/coe/halls", token, nil, &halls), "list halls")
	for _, hall := range halls {
		if hall.Name == name {
			return hall
		}
	}
	t.Fatalf("hall %s not found", name)
	return services.HallView{}
}

func futureDate(days int) string {
	return time.Now().AddDate(0, 0, days).Format("2006-01-02")
}

func TestPortalEndToEnd(t *testing.T) {
	c, db := setup(t)

	adminA := login(t, c, "ananya.rao@iecc.edu")
	adminB := login(t, c, "vikram.menon@iecc.edu")
	student := login(t, c, "aarav.sharma@student.iecc.edu")
	invigilator := login(t, c, "suresh.kumar@iecc.edu")

	t.Run("health and authentication", func(t *testing.T) {
		res, err := http.Get(c.base + "/health")
		if err != nil {
			t.Fatalf("health: %v", err)
		}
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK {
			t.Fatalf("health status = %d", res.StatusCode)
		}

		status, _ := c.request(http.MethodGet, "/coe/dashboard", "", nil)
		mustStatus(t, status, http.StatusUnauthorized, "dashboard without a token")

		status, _ = c.request(http.MethodGet, "/coe/dashboard", "not-a-jwt", nil)
		mustStatus(t, status, http.StatusUnauthorized, "dashboard with a malformed token")

		var me models.PublicUser
		mustOK(t, c.data(http.MethodGet, "/auth/me", adminA.Token, nil, &me), "auth/me")
		if me.Email != "ananya.rao@iecc.edu" || me.Role != models.RoleAdmin {
			t.Fatalf("unexpected profile: %+v", me)
		}
	})

	t.Run("role gates", func(t *testing.T) {
		status, _ := c.request(http.MethodGet, "/coe/dashboard", student.Token, nil)
		mustStatus(t, status, http.StatusForbidden, "student calling an admin endpoint")

		var halls []services.HallView
		status = c.data(http.MethodGet, "/coe/halls", student.Token, nil, &halls)
		mustStatus(t, status, http.StatusForbidden, "student listing halls")

		status, _ = c.request(http.MethodGet, "/coe/exams/my-seat", adminA.Token, nil)
		mustStatus(t, status, http.StatusForbidden, "administrator calling the student seat endpoint")
	})

	t.Run("ownership isolation", func(t *testing.T) {
		cs301 := findExam(t, c, adminA.Token, "CS301")

		var exam services.ExamView
		status := c.data(http.MethodGet, fmt.Sprintf("/coe/exams/%d", cs301.ID), adminB.Token, nil, &exam)
		mustStatus(t, status, http.StatusNotFound, "other administrator reading an exam")

		hallA := findHall(t, c, adminA.Token, "Hall A")
		status = c.data(http.MethodGet, fmt.Sprintf("/coe/halls/%d", hallA.ID), adminB.Token, nil, &hallA)
		mustStatus(t, status, http.StatusNotFound, "other administrator reading a hall")
	})

	t.Run("hall with live allocations is immutable", func(t *testing.T) {
		hallA := findHall(t, c, adminA.Token, "Hall A")
		if hallA.ActiveAllocations == 0 {
			t.Fatal("seed expected Hall A to have live allocations")
		}
		status, _ := c.request(http.MethodPut, fmt.Sprintf("/coe/halls/%d", hallA.ID), adminA.Token, map[string]any{
			"name": "Hall A", "block": "Block A", "rows": 6, "seats_per_row": 10, "capacity": 60,
		})
		mustStatus(t, status, http.StatusConflict, "editing a hall with live allocations")
	})

	t.Run("student sees only their own published seats", func(t *testing.T) {
		var seats []services.MySeatItem
		mustOK(t, c.data(http.MethodGet, "/coe/exams/my-seat", student.Token, nil, &seats), "my-seat")
		if len(seats) != 1 {
			t.Fatalf("expected 1 published seat for the seeded student, got %d", len(seats))
		}
		for _, seat := range seats {
			if seat.SeatLabel == "" || seat.HallName == "" {
				t.Fatalf("incomplete seat: %+v", seat)
			}
		}

		var otherStudents int64
		if err := db.Model(&models.SeatAllocation{}).
			Where("user_id <> ? AND status = ?", student.User.ID, models.StatusActive).
			Count(&otherStudents).Error; err != nil {
			t.Fatalf("count allocations: %v", err)
		}
		if otherStudents == 0 {
			t.Fatal("seed should contain allocations for other students")
		}
	})

	t.Run("invigilator sees only assigned halls and accurate counts", func(t *testing.T) {
		var assignments []repositories.AssignmentView
		mustOK(t, c.data(http.MethodGet, "/coe/invigilator/assignments", invigilator.Token, nil, &assignments), "invigilator assignments")
		if len(assignments) != 1 {
			t.Fatalf("expected one published assignment, got %d", len(assignments))
		}
		cs302 := findExam(t, c, adminA.Token, "CS302")
		if assignments[0].ExaminationID != cs302.ID {
			t.Fatalf("assignment points at the wrong examination: %+v", assignments[0])
		}

		var chart services.ExamChart
		mustOK(t, c.data(http.MethodGet, fmt.Sprintf("/coe/exams/%d/chart", cs302.ID), invigilator.Token, nil, &chart), "invigilator chart")
		if len(chart.Halls) != 1 {
			t.Fatalf("invigilator should see exactly one hall, got %d", len(chart.Halls))
		}
		if chart.Halls[0].HallName != "Hall A" {
			t.Fatalf("invigilator saw the wrong hall: %s", chart.Halls[0].HallName)
		}
		if chart.AllocatedCount != 10 || chart.TotalOccupied != 10 {
			t.Fatalf("invigilator counts should be scoped to their hall: allocated=%d occupied=%d",
				chart.AllocatedCount, chart.TotalOccupied)
		}

		status, _ := c.request(http.MethodGet, fmt.Sprintf("/coe/exams/%d/chart", cs302.ID), student.Token, nil)
		mustStatus(t, status, http.StatusForbidden, "student reading the staff chart")
	})

	t.Run("draft to allocated to published workflow", func(t *testing.T) {
		cs301 := findExam(t, c, adminA.Token, "CS301")
		if cs301.ExamStatus != models.ExamDraft {
			t.Fatalf("seed expected CS301 to be draft, got %s", cs301.ExamStatus)
		}
		if cs301.CandidateCount != 15 {
			t.Fatalf("seed expected 15 candidates, got %d", cs301.CandidateCount)
		}

		var summary services.AllocationSummary
		mustOK(t, c.data(http.MethodPost, fmt.Sprintf("/coe/exams/%d/allocate", cs301.ID), adminA.Token, nil, &summary), "allocate")
		if summary.Status != models.ExamAllocated || summary.AllocatedCount != 15 {
			t.Fatalf("unexpected allocation summary: %+v", summary)
		}

		var chart services.ExamChart
		mustOK(t, c.data(http.MethodGet, fmt.Sprintf("/coe/exams/%d/chart", cs301.ID), adminA.Token, nil, &chart), "admin chart")
		if chart.AllocatedCount != 15 || chart.TotalOccupied != 15 {
			t.Fatalf("chart counts = allocated %d, occupied %d", chart.AllocatedCount, chart.TotalOccupied)
		}

		var occupied *services.ChartSeat
		var conflict *services.ChartSeat
		var vacant *services.ChartSeat
		var hallID uint64
		for _, hall := range chart.Halls {
			for index := range hall.Seats {
				seat := hall.Seats[index]
				if seat.Occupied && seat.AllocationID != nil {
					if occupied == nil {
						copy := seat
						occupied = &copy
						hallID = hall.HallID
					} else if conflict == nil && seat.SeatLabel != occupied.SeatLabel {
						copy := seat
						conflict = &copy
					}
				}
				if !seat.Occupied && vacant == nil {
					copy := seat
					vacant = &copy
				}
			}
		}
		if occupied == nil || vacant == nil || conflict == nil {
			t.Fatal("expected two occupied seats and one vacant seat in the chart")
		}

		var moved services.MoveResult
		mustOK(t, c.data(http.MethodPut, fmt.Sprintf("/coe/exams/allocations/%d", *occupied.AllocationID), adminA.Token, map[string]any{
			"hall_id": hallID, "seat_label": vacant.SeatLabel,
		}, &moved), "move seat")
		if moved.SeatLabel != vacant.SeatLabel || moved.HallID != hallID {
			t.Fatalf("unexpected move result: %+v", moved)
		}

		status, _ := c.request(http.MethodPut, fmt.Sprintf("/coe/exams/allocations/%d", *occupied.AllocationID), adminA.Token, map[string]any{
			"hall_id": hallID, "seat_label": conflict.SeatLabel,
		})
		mustStatus(t, status, http.StatusConflict, "moving onto another student's occupied seat")

		var published services.PublishResult
		mustOK(t, c.data(http.MethodPost, fmt.Sprintf("/coe/exams/%d/publish", cs301.ID), adminA.Token, nil, &published), "publish")
		if published.Status != models.ExamPublished {
			t.Fatalf("publish status = %s", published.Status)
		}

		status, _ = c.request(http.MethodDelete, fmt.Sprintf("/coe/exams/%d/allocations", cs301.ID), adminA.Token, nil)
		mustStatus(t, status, http.StatusConflict, "clearing a published plan")

		status, _ = c.request(http.MethodPost, fmt.Sprintf("/coe/exams/%d/allocate", cs301.ID), adminA.Token, nil)
		mustStatus(t, status, http.StatusConflict, "re-allocating a published exam")

		status, _ = c.request(http.MethodDelete, fmt.Sprintf("/coe/exams/%d", cs301.ID), adminA.Token, nil)
		mustStatus(t, status, http.StatusConflict, "deleting a published exam")
	})

	t.Run("same-day clash detection and cancellation", func(t *testing.T) {
		var students []models.PublicUser
		mustOK(t, c.data(http.MethodGet, "/coe/students", adminA.Token, nil, &students), "list students")
		if len(students) < 2 {
			t.Fatal("seed did not create enough students")
		}
		date := futureDate(21)

		createExam := func(code, start, end string) services.ExamView {
			var created models.Examination
			mustOK(t, c.data(http.MethodPost, "/coe/exams", adminA.Token, map[string]any{
				"course_code": code, "course_name": code + " integration test",
				"exam_date": date, "start_time": start, "end_time": end,
			}, &created), "create "+code)
			return findExam(t, c, adminA.Token, code)
		}

		first := createExam("INT101", "09:00", "11:00")
		second := createExam("INT102", "10:00", "12:00")

		addCandidate := func(examID, userID uint64, register string) int {
			var ignored json.RawMessage
			return c.data(http.MethodPost, fmt.Sprintf("/coe/exams/%d/candidates", examID), adminA.Token, map[string]any{
				"candidates": []map[string]any{{
					"user_id": userID, "dept": "CSE", "register_no": register,
				}},
			}, &ignored)
		}

		mustOK(t, addCandidate(first.ID, students[0].ID, "INT-001"), "add first candidate")

		status, env := c.request(http.MethodPost, fmt.Sprintf("/coe/exams/%d/candidates", second.ID), adminA.Token, map[string]any{
			"candidates": []map[string]any{{
				"user_id": students[0].ID, "dept": "CSE", "register_no": "INT-002",
			}},
		})
		mustStatus(t, status, http.StatusConflict, "overlapping candidate")
		if env.Error == nil || env.Error.Code == "" {
			t.Fatalf("clash response should carry a structured error, got %s", env.Data)
		}

		mustOK(t, addCandidate(second.ID, students[1].ID, "INT-003"), "add non-clashing candidate")

		mustOK(t, c.data(http.MethodPost, fmt.Sprintf("/coe/exams/%d/cancel", second.ID), adminA.Token, nil, &json.RawMessage{}), "cancel draft exam")
		var cancelled services.ExamView
		mustOK(t, c.data(http.MethodGet, fmt.Sprintf("/coe/exams/%d", second.ID), adminA.Token, nil, &cancelled), "reload cancelled exam")
		if cancelled.ExamStatus != models.ExamCancelled {
			t.Fatalf("cancel status = %s", cancelled.ExamStatus)
		}
		status, _ = c.request(http.MethodPost, fmt.Sprintf("/coe/exams/%d/allocate", second.ID), adminA.Token, nil)
		mustStatus(t, status, http.StatusConflict, "allocating a cancelled exam")
	})

	t.Run("audit trail is appended and scoped to the owner", func(t *testing.T) {
		var logs []map[string]any
		mustOK(t, c.data(http.MethodGet, "/coe/audit-logs?limit=100", adminA.Token, nil, &logs), "audit logs")
		if len(logs) == 0 {
			t.Fatal("expected seeded audit entries")
		}
		var actions []string
		for _, entry := range logs {
			action, _ := entry["action"].(string)
			actions = append(actions, action)
		}
		joined := strings.Join(actions, ",")
		for _, expected := range []string{"hall.created", "exam.published", "allocation.generated", "exam.cancelled"} {
			if !strings.Contains(joined, expected) {
				t.Errorf("audit trail missing %q; got %v", expected, actions)
			}
		}

		var otherLogs []map[string]any
		mustOK(t, c.data(http.MethodGet, "/coe/audit-logs?limit=100", adminB.Token, nil, &otherLogs), "other admin audit logs")
		for _, entry := range otherLogs {
			if actorID, ok := entry["actor_user_id"].(float64); ok && uint64(actorID) == adminA.User.ID {
				t.Fatalf("admin B can see admin A's audit entry: %+v", entry)
			}
		}
	})
}
