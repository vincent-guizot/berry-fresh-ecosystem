package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"berryfresh/core/internal/common/contract"
	"berryfresh/core/internal/config"
	"berryfresh/core/internal/constants"
	"berryfresh/core/internal/database"
	"berryfresh/core/internal/docs"
	"berryfresh/core/internal/middleware"
	"berryfresh/core/internal/modules/analytics"
	"berryfresh/core/internal/modules/catalog"
	"berryfresh/core/internal/modules/commerce"
	"berryfresh/core/internal/modules/identity"
	"berryfresh/core/internal/modules/inventory"
	"berryfresh/core/internal/modules/retail"
	"berryfresh/core/internal/observability"
	"berryfresh/core/internal/outbox"

	"github.com/gofiber/fiber/v3"
)

func main() {
	cfg := config.LoadConfig()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Connect PostgreSQL (Neon / URL / Local localhost:1000 fallback)
	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Printf("[Main] Warning: DB error: %v", err)
	}
	defer db.Close()

	// Initialize Transactional Outbox with RabbitMQ
	var outboxPool = db.Pool
	outboxSvc := outbox.NewOutboxService(outboxPool, cfg.RabbitMQURL, cfg.RabbitMQExchange)
	outboxSvc.StartWorker(ctx, 3*time.Second)
	defer outboxSvc.Close()

	// Initialize FEFO Stock Reservation Background Sweeper
	reservationSweeper := commerce.NewReservationSweeper(db, outboxSvc)
	reservationSweeper.Start(ctx, 1*time.Minute)

	// Observability tracker
	tracker := observability.NewTracker(200)

	// Fiber v3 Application with standardized error handler
	app := fiber.New(fiber.Config{
		AppName:      cfg.AppName,
		ServerHeader: "Berry-Fresh-Core/1.0",
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		ErrorHandler: func(c fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			return contract.SendError(c, code, "", err.Error(), nil)
		},
	})

	// Global Middlewares
	app.Use(contract.RequestIDMiddleware())
	app.Use(tracker.Middleware())
	app.Use(middleware.NewCORS(cfg.CORSAllowOrigins))

	// OpenAPI / Swagger UI
	docs.RegisterRoutes(app)

	// Observability Routes (public + admin-protected)
	requireAuth := middleware.RequireAuth(cfg.JWTAccessSecret)
	requireAdmin := middleware.RequireRoles(constants.RoleOwner, constants.RoleAdmin)
	app.Get("/health", tracker.Health(cfg, db))
	app.Get("/version", tracker.Version(cfg))
	app.Get("/public", tracker.PublicInfo(cfg))
	app.Get("/monitoring", requireAuth, requireAdmin, tracker.Monitoring(cfg, db))
	app.Get("/activities", requireAuth, requireAdmin, tracker.Activities())

	// Domain Handlers
	authHandler := identity.NewAuthHandler(cfg, db)
	catalogHandler := catalog.NewCatalogHandler(db)
	inventoryHandler := inventory.NewInventoryHandler(db, outboxSvc)
	retailHandler := retail.NewRetailHandler(db, outboxSvc)
	commerceHandler := commerce.NewCommerceHandler(db, outboxSvc)
	analyticsHandler := analytics.NewAnalyticsHandler(db)

	// API v1 Routing
	api := app.Group("/api/v1")

	// Observability aliases under /api/v1
	api.Get("/health", tracker.Health(cfg, db))
	api.Get("/version", tracker.Version(cfg))
	api.Get("/public", tracker.PublicInfo(cfg))
	api.Get("/monitoring", requireAuth, requireAdmin, tracker.Monitoring(cfg, db))
	api.Get("/activities", requireAuth, requireAdmin, tracker.Activities())

	// 1. Identity & Auth Routes
	auth := api.Group("/auth")
	auth.Post("/login", authHandler.Login)
	auth.Get("/me", authHandler.Me, middleware.RequireAuth(cfg.JWTAccessSecret))

	// 2. Master Catalog Routes
	cat := api.Group("/catalog")
	cat.Get("/products", catalogHandler.GetProducts)
	cat.Get("/products/:id", catalogHandler.GetProductByID)
	cat.Get("/plu-quick-keys", catalogHandler.GetPLUQuickKeys)

	// 3. Inventory & Batches (FEFO)
	inv := api.Group("/inventory")
	inv.Get("/batches", inventoryHandler.GetBatches)
	inv.Get("/balances", inventoryHandler.GetBalances)
	inv.Post("/adjustments", inventoryHandler.RecordAdjustment)

	// 4. Retail POS Routes
	ret := api.Group("/retail")
	ret.Get("/shifts/current", retailHandler.GetCurrentShift)
	ret.Get("/shifts/history", retailHandler.GetShiftHistory)
	ret.Post("/shifts/open", retailHandler.OpenShift)
	ret.Post("/shifts/close", retailHandler.CloseShift)
	ret.Post("/sales/checkout", retailHandler.CheckoutSale)
	ret.Get("/sales/qris/generate", retailHandler.GenerateDynamicQRIS)

	// 5. Commerce E-Commerce Routes
	comm := api.Group("/commerce")
	comm.Get("/orders", commerceHandler.GetOrders)
	comm.Post("/orders/checkout", commerceHandler.CheckoutOrder)
	comm.Post("/orders/:id/pay", commerceHandler.PayOrder)
	comm.Post("/orders/:id/cancel", commerceHandler.CancelOrder)
	comm.Post("/orders/:id/refund", commerceHandler.RefundOrder)
	comm.Patch("/orders/:id/fulfillment", commerceHandler.UpdateFulfillment)
	comm.Get("/orders/:orderNumber", commerceHandler.GetOrderByNumber)

	// 6. Analytics & Dashboard Telemetry Routes
	anl := api.Group("/analytics")
	anl.Get("/overview", analyticsHandler.GetOverview)

	// Standardized 404 handler
	app.Use(func(c fiber.Ctx) error {
		return contract.SendError(c, fiber.StatusNotFound, constants.ErrCodeNotFound, "Endpoint not found", nil)
	})

	// Graceful Shutdown
	go func() {
		addr := fmt.Sprintf(":%s", cfg.AppPort)
		log.Printf("🍓 Berry Fresh Core API starting on http://localhost%s", addr)
		log.Printf("📘 Swagger UI available at http://localhost%s/api/docs", addr)
		if err := app.Listen(addr); err != nil {
			log.Printf("[Server] Terminating listener: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("[Shutdown] Gracefully terminating Berry Fresh Core...")
	_ = app.Shutdown()
	cancel()
}
