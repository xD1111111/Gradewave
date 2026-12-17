package app

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/xD1111111/Gradewave/internal/auth"
	"github.com/xD1111111/Gradewave/internal/store"
)

func testDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	control, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(control.Close)
	schema := "gradewave_test_" + strings.ReplaceAll(uuid.NewV4().String(), "-", "")
	execTestSQL(t, control, "CREATE SCHEMA "+schema)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := control.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	})
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func execTestSQL(t *testing.T, pool *pgxpool.Pool, sql string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), sql); err != nil {
		t.Fatal(err)
	}
}

func testApp(t *testing.T, pool *pgxpool.Pool) *fiber.App {
	t.Helper()
	if err := store.Migrate(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	raw := fmt.Sprintf(`[
		{"role":"admin","token":"%064x"},
		{"role":"teacher","id":1,"token":"%064x"},
		{"role":"teacher","id":2,"token":"%064x"},
		{"role":"student","id":1,"token":"%064x"},
		{"role":"student","id":2,"token":"%064x"}
	]`, 1, 2, 3, 4, 5)
	tokens, err := auth.ParseTokens(raw)
	if err != nil {
		t.Fatal(err)
	}
	return newApp(pool, tokens, slog.New(slog.DiscardHandler)).fiber
}

func sendRequest(app *fiber.App, token int, method, path, body string) (int, []byte, error) {
	request := httptest.NewRequest(method, "/api"+path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if token > 0 {
		request.Header.Set("Authorization", fmt.Sprintf("Bearer %064x", token))
	}
	response, err := app.Test(request, fiber.TestConfig{Timeout: 10 * time.Second})
	if err != nil {
		return 0, nil, err
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	return response.StatusCode, data, err
}

func request(t *testing.T, app *fiber.App, token int, method, path, body string, want int) []byte {
	t.Helper()
	status, data, err := sendRequest(app, token, method, path, body)
	if err != nil || status != want {
		t.Fatalf("%s %s: status %d, want %d; body=%s, err=%v", method, path, status, want, data, err)
	}
	return data
}

func decodeResponse[T any](t *testing.T, data []byte) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("decode response %s: %v", data, err)
	}
	return result
}

func requireErrorCode(t *testing.T, data []byte, code string) {
	t.Helper()
	response := decodeResponse[struct {
		Code string `json:"code"`
	}](t, data)
	if response.Code != code {
		t.Fatalf("error code = %q, want %q", response.Code, code)
	}
}

func seedCatalog(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	execTestSQL(t, pool, `
		INSERT INTO groups (code) VALUES ('IM-11'), ('IM-12'), ('IM-13');
		INSERT INTO students (group_id, student_number, full_name)
		VALUES (1, 'S1', 'Student One'), (1, 'S2', 'Student Two'), (2, 'S3', 'Student Three'), (3, 'S4', 'Student Four');
		INSERT INTO teachers (full_name, email)
		VALUES ('Teacher One', 'one@example.test'), ('Teacher Two', 'two@example.test'), ('Teacher Three', 'three@example.test');
		INSERT INTO courses (code, title) VALUES ('DB', 'Databases'), ('NET', 'Networks'), ('MATH', 'Mathematics');
	`)
}
