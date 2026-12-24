package contract

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"berryfresh/core/internal/constants"

	"github.com/gofiber/fiber/v3"
)

func TestEnvelopeAndRequestID(t *testing.T) {
	app := fiber.New()
	app.Use(RequestIDMiddleware())

	app.Get("/ok", func(c fiber.Ctx) error {
		return OK(c, "Loaded", fiber.Map{"hello": "world"}, fiber.Map{
			"pagination": BuildPagination(1, 20, 45),
		})
	})

	app.Get("/fail", func(c fiber.Ctx) error {
		return SendError(c, fiber.StatusNotFound, constants.ErrCodeNotFound, "Missing item", nil)
	})

	// Test custom X-Request-Id propagation
	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	req.Header.Set(constants.HeaderRequestID, "req-test-123")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if got := resp.Header.Get(constants.HeaderRequestID); got != "req-test-123" {
		t.Fatalf("expected X-Request-Id req-test-123, got %q", got)
	}

	var body map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	for _, key := range []string{"success", "message", "data", "meta", "error", "requestId"} {
		if _, exists := body[key]; !exists {
			t.Fatalf("missing canonical envelope key %q", key)
		}
	}
	if body["requestId"] != "req-test-123" || body["error"] != nil {
		t.Fatalf("unexpected envelope values: %+v", body)
	}

	// Test error envelope + auto-generated request ID
	req2 := httptest.NewRequest(http.MethodGet, "/fail", nil)
	resp2, err := app.Test(req2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp2.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp2.StatusCode)
	}
	var errBody map[string]interface{}
	if err := json.NewDecoder(resp2.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if errBody["success"] != false || errBody["data"] != nil || errBody["meta"] != nil {
		t.Fatalf("unexpected error envelope: %+v", errBody)
	}
	if errBody["requestId"] == "" || errBody["requestId"] == nil {
		t.Fatalf("expected generated requestId")
	}
}

func TestBuildPagination(t *testing.T) {
	p := BuildPagination(2, 20, 45)
	if p.TotalPages != 3 || !p.HasNextPage || !p.HasPrevPage {
		t.Fatalf("unexpected pagination: %+v", p)
	}
	p2 := PaginationFromOffset(0, 50, 10)
	if p2.Page != 1 || p2.TotalPages != 1 || p2.HasNextPage || p2.HasPrevPage {
		t.Fatalf("unexpected offset pagination: %+v", p2)
	}
}
