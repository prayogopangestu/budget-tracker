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

	"backend-budget-tracker/internal/application/usecase"
	"backend-budget-tracker/internal/domain/service"
	"backend-budget-tracker/internal/infrastructure/auth"
	"backend-budget-tracker/internal/infrastructure/config"
	"backend-budget-tracker/internal/infrastructure/logger"
	"backend-budget-tracker/internal/infrastructure/messaging/kafka"
	"backend-budget-tracker/internal/infrastructure/persistence/postgres"
	"backend-budget-tracker/internal/presentation/route"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load("./configs")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	log := logger.New(cfg.Log.Level)
	log.Info("Starting Budget Tracker API", "version", "1.0.0", "env", cfg.Server.Env)

	// Initialize database
	db, err := postgres.NewConnection(&cfg.Database, log)
	if err != nil {
		log.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Initialize Kafka producer
	kafkaProducer, err := kafka.NewProducer(cfg.Kafka.Brokers, log)
	if err != nil {
		log.Error("Failed to create Kafka producer", "error", err)
		os.Exit(1)
	}
	defer kafkaProducer.Close()

	// Initialize JWT manager
	jwtManager := auth.NewJWTManager(
		cfg.JWT.Secret,
		cfg.JWT.AccessExpiry,
		cfg.JWT.RefreshExpiry,
	)

	// Initialize password hasher
	passwordHasher := auth.NewPasswordHasher()

	// Initialize repositories
	userRepo := postgres.NewUserRepository(db)
	transactionRepo := postgres.NewTransactionRepository(db)
	categoryRepo := postgres.NewCategoryRepository(db)
	budgetRepo := postgres.NewBudgetRepository(db)
	recurringRepo := postgres.NewRecurringTransactionRepository(db)

	// Initialize services
	transactionService := service.NewTransactionService(transactionRepo, budgetRepo, categoryRepo)

	// Initialize use cases
	authUseCase := usecase.NewAuthUseCase(userRepo, jwtManager, passwordHasher)
	userUseCase := usecase.NewUserUseCase(userRepo, passwordHasher)
	transactionUseCase := usecase.NewTransactionUseCase(transactionRepo, categoryRepo, transactionService, kafkaProducer)
	categoryUseCase := usecase.NewCategoryUseCase(categoryRepo)
	budgetUseCase := usecase.NewBudgetUseCase(budgetRepo, categoryRepo, kafkaProducer)
	recurringUseCase := usecase.NewRecurringUseCase(recurringRepo, transactionRepo, categoryRepo, kafkaProducer)
	reportUseCase := usecase.NewReportUseCase(transactionRepo, categoryRepo)

	// Create Gin app
	app := gin.New()
	app.Use(gin.Recovery())

	// Setup routes
	routes := &route.Routes{
		AuthInputPort:        authUseCase,
		UserInputPort:        userUseCase,
		TransactionInputPort: transactionUseCase,
		CategoryInputPort:    categoryUseCase,
		BudgetInputPort:      budgetUseCase,
		RecurringInputPort:   recurringUseCase,
		ReportInputPort:      reportUseCase,
		Logger:               log,
		JWTManager:           jwtManager,
	}
	route.SetupRoutes(app, routes)

	// Start server in a goroutine
	go func() {
		addr := fmt.Sprintf(":%d", cfg.Server.Port)
		log.Info("Server starting", "address", addr)
		if err := app.Run(addr); err != nil && err != http.ErrServerClosed {
			log.Error("Server error", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit
	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: app.Handler(),
	}
	if err := server.Shutdown(ctx); err != nil {
		log.Error("Server shutdown error", "error", err)
	}

	log.Info("Server stopped")
}
