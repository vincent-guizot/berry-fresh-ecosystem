package observability

import (
	"runtime"
	"sync"
	"time"

	"berryfresh/core/internal/common/contract"
	"berryfresh/core/internal/config"
	"berryfresh/core/internal/constants"
	"berryfresh/core/internal/database"

	"github.com/gofiber/fiber/v3"
)

// ActivityEntry records a recent HTTP request summary for admin observability.
type ActivityEntry struct {
	RequestID  string `json:"requestId"`
	Method     string `json:"method"`
	Path       string `json:"path"`
	Status     int    `json:"status"`
	DurationMs int64  `json:"durationMs"`
	Timestamp  string `json:"timestamp"`
}

// Tracker stores lightweight in-memory request metrics and recent activity logs.
type Tracker struct {
	startedAt time.Time
	mu        sync.RWMutex
	totalReqs int64
	errorReqs int64
	entries   []ActivityEntry
	maxLogs   int
}

// NewTracker constructs a new observability tracker.
func NewTracker(maxLogs int) *Tracker {
	if maxLogs <= 0 {
		maxLogs = 100
	}
	return &Tracker{
		startedAt: time.Now(),
		entries:   make([]ActivityEntry, 0, maxLogs),
		maxLogs:   maxLogs,
	}
}

// Middleware records request latency, status, and recent activity.
func (t *Tracker) Middleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		status := c.Response().StatusCode()
		duration := time.Since(start).Milliseconds()

		t.mu.Lock()
		t.totalReqs++
		if status >= 400 {
			t.errorReqs++
		}
		entry := ActivityEntry{
			RequestID:  contract.GetRequestID(c),
			Method:     c.Method(),
			Path:       c.Path(),
			Status:     status,
			DurationMs: duration,
			Timestamp:  time.Now().UTC().Format(time.RFC3339),
		}
		if len(t.entries) >= t.maxLogs {
			copy(t.entries, t.entries[1:])
			t.entries[len(t.entries)-1] = entry
		} else {
			t.entries = append(t.entries, entry)
		}
		t.mu.Unlock()
		return err
	}
}

// Health returns service liveness and database readiness.
func (t *Tracker) Health(cfg *config.Config, db *database.Database) fiber.Handler {
	return func(c fiber.Ctx) error {
		dbReady := db != nil && db.IsConnected()
		return contract.OK(c, "Service is healthy", fiber.Map{
			"status":         "healthy",
			"service":        constants.ServiceName,
			"appName":        cfg.AppName,
			"environment":    cfg.AppEnv,
			"version":        constants.AppVersion,
			"databaseReady":  dbReady,
			"dbProvider":     cfg.DBProvider,
			"outboxActive":   true,
			"uptimeSeconds":  int64(time.Since(t.startedAt).Seconds()),
			"timestamp":      time.Now().UTC().Format(time.RFC3339),
		}, nil)
	}
}

// Version returns service version metadata.
func (t *Tracker) Version(cfg *config.Config) fiber.Handler {
	return func(c fiber.Ctx) error {
		return contract.OK(c, "Version retrieved successfully", fiber.Map{
			"service":     constants.ServiceName,
			"appName":     cfg.AppName,
			"version":     constants.AppVersion,
			"environment": cfg.AppEnv,
			"goVersion":   runtime.Version(),
		}, nil)
	}
}

// PublicInfo returns safe, unauthenticated ecosystem metadata.
func (t *Tracker) PublicInfo(cfg *config.Config) fiber.Handler {
	return func(c fiber.Ctx) error {
		return contract.OK(c, "Public service metadata retrieved successfully", fiber.Map{
			"name":        cfg.AppName,
			"service":     constants.ServiceName,
			"version":     constants.AppVersion,
			"environment": cfg.AppEnv,
			"docsUrl":     "/api/docs",
			"openapiUrl":  "/api/docs.json",
			"healthUrl":   "/health",
			"modules": []string{
				"identity",
				"catalog",
				"inventory",
				"retail",
				"commerce",
				"analytics",
			},
		}, nil)
	}
}

// Monitoring returns runtime metrics for Admin/Owner accounts.
func (t *Tracker) Monitoring(cfg *config.Config, db *database.Database) fiber.Handler {
	return func(c fiber.Ctx) error {
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)

		t.mu.RLock()
		total := t.totalReqs
		errors := t.errorReqs
		t.mu.RUnlock()

		return contract.OK(c, "Monitoring metrics retrieved successfully", fiber.Map{
			"service":       constants.ServiceName,
			"environment":   cfg.AppEnv,
			"databaseReady": db != nil && db.IsConnected(),
			"dbProvider":    cfg.DBProvider,
			"uptimeSeconds": int64(time.Since(t.startedAt).Seconds()),
			"requests": fiber.Map{
				"total":  total,
				"errors": errors,
			},
			"runtime": fiber.Map{
				"goroutines": runtime.NumGoroutine(),
				"heapAllocMB": float64(mem.HeapAlloc) / (1024 * 1024),
				"sysMemMB":    float64(mem.Sys) / (1024 * 1024),
				"goVersion":   runtime.Version(),
			},
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		}, nil)
	}
}

// Activities returns recent request activity entries for Admin/Owner accounts.
func (t *Tracker) Activities() fiber.Handler {
	return func(c fiber.Ctx) error {
		t.mu.RLock()
		items := make([]ActivityEntry, len(t.entries))
		for i := range t.entries {
			items[i] = t.entries[len(t.entries)-1-i]
		}
		t.mu.RUnlock()

		pagination := contract.BuildPagination(1, constants.MaxPageLimit, len(items))
		return contract.OK(c, "Recent activities retrieved successfully", items, fiber.Map{
			"pagination": pagination,
		})
	}
}
