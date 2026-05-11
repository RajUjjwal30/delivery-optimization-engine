// Package main is the entry point for the order service.
// It wires everything together: config → database → repositories → services → controllers → server.
// This pattern is called the Composition Root.
//
// Spring Boot equivalent:
//
//	@SpringBootApplication
//	public class OrderServiceApplication {
//	    public static void main(String[] args) {
//	        SpringApplication.run(OrderServiceApplication.class, args);
//	    }
//	}
//
// Spring Boot's main class is tiny because Spring does all the wiring automatically.
// In Go, you wire everything manually in main.go — verbose but completely transparent.
// You know exactly what depends on what. No hidden magic.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/RajUjjwal30/order-service/config"
	"github.com/RajUjjwal30/order-service/internal/controller"
	"github.com/RajUjjwal30/order-service/internal/model"
	"github.com/RajUjjwal30/order-service/internal/repository"
	"github.com/RajUjjwal30/order-service/internal/service"
)

func main() {

	// ── STEP 1: Load Configuration ────────────────────────────────────────
	// First thing: load config. Everything else depends on it.
	// Spring Boot: reads application.properties before starting any beans.
	cfg := config.Load()

	// ── STEP 2: Initialize Logger ─────────────────────────────────────────
	// Second thing: logger. Every layer needs it.
	// Initialize before DB connection so we can log connection errors.
	//
	// Spring Boot: Logback is initialized automatically before Spring context.
	var logger *zap.Logger
	var err error

	if cfg.Environment == "production" {
		logger, err = zap.NewProduction()
		// NewProduction() outputs JSON logs — machine readable
		// {"level":"info","ts":1234567890,"msg":"order created","order_id":"abc"}
		// Perfect for log aggregators (Datadog, ELK, CloudWatch)
	} else {
		logger, err = zap.NewDevelopment()
		// NewDevelopment() outputs human-readable colored logs
		// 2024-01-15T10:30:00 INFO order created {"order_id": "abc"}
	}
	if err != nil {
		log.Fatal("failed to initialize logger:", err)
	}
	defer logger.Sync()
	// Sync() flushes any buffered log entries.
	// defer ensures this runs when main() exits, even on panic.

	logger.Info("starting order service",
		zap.String("environment", cfg.Environment),
		zap.String("port", cfg.Port),
	)

	// ── STEP 3: Connect to PostgreSQL ─────────────────────────────────────
	// Spring Boot: Spring reads spring.datasource.* and creates DataSource bean.
	// Go: you create the connection explicitly.
	gormConfig := &gorm.Config{}

	if cfg.Environment == "development" {
		// In development, log every SQL query GORM generates.
		// Equivalent to: spring.jpa.show-sql=true
		// In production, this would flood your logs — keep it off.
		gormConfig.Logger = gormlogger.Default.LogMode(gormlogger.Info)
	} else {
		gormConfig.Logger = gormlogger.Default.LogMode(gormlogger.Silent)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), gormConfig)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
		// logger.Fatal logs the error then calls os.Exit(1).
		// We cannot run without a database. Crash immediately with a clear message.
		// Spring Boot: crashes at startup if datasource is unreachable.
	}

	logger.Info("connected to postgresql")

	// ── STEP 4: AutoMigrate — Create Tables ───────────────────────────────
	// GORM reads the Order struct, its tags, and creates the table.
	// Safe to run every startup — it only adds missing columns, never drops.
	//
	// Spring Boot equivalent: spring.jpa.hibernate.ddl-auto=update
	//
	// Production note:
	//   In real production, you use migration tools (golang-migrate, Atlas)
	//   instead of AutoMigrate, for more control.
	//   AutoMigrate is excellent for learning and development.
	err = db.AutoMigrate(&model.Order{})
	if err != nil {
		logger.Fatal("failed to run database migrations", zap.Error(err))
	}

	logger.Info("database tables ready")

	// ── STEP 5: Wire Up Layers (Dependency Injection) ─────────────────────
	// This is Dependency Injection done manually — no framework needed.
	// You can see exactly what each layer receives.
	//
	// Spring Boot:
	//   @Autowired does this automatically.
	//   Spring scans @Repository, @Service, @Controller beans.
	//   Creates instances and injects dependencies.
	//   In Go: no annotation scanning, no magic, you write it once in main.go.
	//
	// The flow: repository needs db → service needs repository → controller needs service
	// Each layer only knows about the layer directly below it.
	orderRepo := repository.NewGormOrderRepository(db, logger)
	orderService := service.NewOrderService(orderRepo, logger)
	orderController := controller.NewOrderController(orderService, logger)

	// ── STEP 6: Setup Gin Router ──────────────────────────────────────────
	// Spring Boot: DispatcherServlet routes requests automatically based on annotations.
	// Gin: you register routes explicitly.
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
		// ReleaseMode: disables debug logging, runs faster
		// Default is DebugMode which logs every registered route on startup
	}

	router := gin.New()
	// gin.New() creates a router with NO default middleware.
	// We add middleware explicitly so we know exactly what runs.
	// gin.Default() adds Logger and Recovery automatically — less transparent.

	// Recovery middleware: if any controller panics (unexpected crash),
	// this catches it and returns 500 instead of crashing the whole server.
	// Spring Boot: Spring MVC catches panics automatically.
	router.Use(gin.Recovery())

	// Custom logger middleware using Zap instead of Gin's built-in logger.
	// Logs every request: method, path, status, latency.
	router.Use(func(ctx *gin.Context) {
		start := time.Now()
		ctx.Next()
		// ctx.Next() calls the next middleware/controller.
		// Everything BEFORE Next() runs before the request is processed.
		// Everything AFTER Next() runs after the response is sent.
		// Spring Boot: equivalent to HandlerInterceptor preHandle/postHandle.

		logger.Info("request",
			zap.String("method", ctx.Request.Method),
			zap.String("path", ctx.Request.URL.Path),
			zap.Int("status", ctx.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.String("ip", ctx.ClientIP()),
		)
	})

	// Health check endpoint — required for Kubernetes liveness/readiness probes.
	// Kubernetes calls this to know if the service is alive.
	// Spring Boot: spring-boot-starter-actuator provides /actuator/health automatically.
	// Go: you define it yourself.
	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"service": "order-service",
		})
	})

	// All API routes are under /api/v1
	// Versioning means you can add /api/v2 later without breaking existing clients.
	// Spring Boot: @RequestMapping("/api/v1") on the controller class.
	// Gin: group prefix on the router.
	v1 := router.Group("/api/v1")
	orderController.RegisterRoutes(v1)

	// ── STEP 7: Start Server with Graceful Shutdown ───────────────────────
	// We start the server in a goroutine so it does not block.
	// Then we wait for a shutdown signal (Ctrl+C or kill command).
	// On signal, we give active requests time to complete before exiting.
	//
	// Spring Boot: graceful shutdown is built in.
	//   server.shutdown.graceful-period=10s in application.properties
	// Go: you implement it explicitly — more code, full control.
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		// Timeouts prevent slow clients from holding connections forever.
		// Spring Boot: server.connection-timeout in application.properties
	}

	// Start server in a goroutine (lightweight thread).
	// Without "go", ListenAndServe blocks forever and code below never runs.
	go func() {
		logger.Info("order service started", zap.String("port", cfg.Port))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	// Block here until we receive a shutdown signal.
	quit := make(chan os.Signal, 1)
	// chan os.Signal is a channel that carries OS signals.
	// Channels are how goroutines communicate safely in Go.

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	// SIGINT  = Ctrl+C (you pressing stop)
	// SIGTERM = Kubernetes sending stop signal before killing the pod

	<-quit
	// <-quit reads from the channel.
	// This BLOCKS until a signal arrives.
	// When signal arrives, execution continues to the lines below.

	logger.Info("shutting down order service...")

	// Give active requests up to 10 seconds to complete.
	// After 10 seconds, force shutdown.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("forced shutdown", zap.Error(err))
	}

	logger.Info("order service stopped cleanly")
}
