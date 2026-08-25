package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"github.com/yaabunayaa/lifelog/backend/internal/accounts"
	"github.com/yaabunayaa/lifelog/backend/internal/auth"
	"github.com/yaabunayaa/lifelog/backend/internal/budgets"
	"github.com/yaabunayaa/lifelog/backend/internal/categories"
	"github.com/yaabunayaa/lifelog/backend/internal/config"
	"github.com/yaabunayaa/lifelog/backend/internal/database"
	"github.com/yaabunayaa/lifelog/backend/internal/fitness"
	"github.com/yaabunayaa/lifelog/backend/internal/health"
	appmiddleware "github.com/yaabunayaa/lifelog/backend/internal/middleware"
	"github.com/yaabunayaa/lifelog/backend/internal/transactions"
	"github.com/yaabunayaa/lifelog/backend/internal/transfers"
	"github.com/yaabunayaa/lifelog/backend/internal/workouts"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		logger.Error("failed to load .env file", "error", err)
		os.Exit(1)
	}
	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := database.NewPool(ctx, cfg)
	if err != nil {
		logger.Error("failed to configure database pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	tokens, err := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTExpiration)
	if err != nil {
		logger.Error("failed to configure authentication", "error", err)
		os.Exit(1)
	}
	authService := auth.NewService(auth.NewRepository(pool), tokens)
	authHandler := auth.NewHandler(authService, logger)
	accountRepository := accounts.NewRepository(pool)
	accountService := accounts.NewService(accountRepository)
	accountHandler := accounts.NewHandler(accountService, logger)
	categoryRepository := categories.NewRepository(pool)
	categoryService := categories.NewService(categoryRepository)
	categoryHandler := categories.NewHandler(categoryService, logger)
	budgetService := budgets.NewService(budgets.NewRepository(pool), categoryRepository)
	budgetHandler := budgets.NewHandler(budgetService, logger)
	transactionService := transactions.NewService(transactions.NewRepository(pool), accountRepository, categoryRepository)
	transactionHandler := transactions.NewHandler(transactionService, logger)
	transferService := transfers.NewService(transfers.NewRepository(pool))
	transferHandler := transfers.NewHandler(transferService, logger)
	fitnessHandler := fitness.NewHandler(fitness.NewService(fitness.NewRepository(pool)), logger)
	workoutHandler := workouts.NewHandler(workouts.NewService(workouts.NewRepository(pool)), logger)

	router := chi.NewRouter()
	router.Use(appmiddleware.Recoverer(logger))
	router.Use(appmiddleware.RequestLogger(logger))
	router.Get("/health", health.NewHandler(pool).ServeHTTP)
	router.Post("/api/v1/auth/register", authHandler.Register)
	router.Post("/api/v1/auth/login", authHandler.Login)
	router.With(auth.RequireAuth(tokens)).Get("/api/v1/auth/me", authHandler.Me)
	router.Group(func(router chi.Router) {
		router.Use(auth.RequireAuth(tokens))
		router.Get("/api/v1/accounts", accountHandler.List)
		router.Post("/api/v1/accounts", accountHandler.Create)
		router.Get("/api/v1/accounts/{id}", accountHandler.Get)
		router.Put("/api/v1/accounts/{id}", accountHandler.Update)
		router.Delete("/api/v1/accounts/{id}", accountHandler.Delete)
		router.Get("/api/v1/categories", categoryHandler.List)
		router.Post("/api/v1/categories", categoryHandler.Create)
		router.Get("/api/v1/categories/{id}", categoryHandler.Get)
		router.Put("/api/v1/categories/{id}", categoryHandler.Update)
		router.Delete("/api/v1/categories/{id}", categoryHandler.Delete)
		router.Get("/api/v1/transactions", transactionHandler.List)
		router.Post("/api/v1/transactions", transactionHandler.Create)
		router.Get("/api/v1/transactions/{id}", transactionHandler.Get)
		router.Put("/api/v1/transactions/{id}", transactionHandler.Update)
		router.Delete("/api/v1/transactions/{id}", transactionHandler.Delete)
		router.Post("/api/v1/transfers", transferHandler.Create)
		router.Get("/api/v1/transfers/{id}", transferHandler.Get)
		router.Get("/api/v1/budgets", budgetHandler.List)
		router.Post("/api/v1/budgets", budgetHandler.Create)
		router.Get("/api/v1/budgets/summary", budgetHandler.Summary)
		router.Get("/api/v1/budgets/{id}", budgetHandler.Get)
		router.Put("/api/v1/budgets/{id}", budgetHandler.Update)
		router.Delete("/api/v1/budgets/{id}", budgetHandler.Delete)
		router.Get("/api/v1/fitness/measurements", fitnessHandler.List)
		router.Post("/api/v1/fitness/measurements", fitnessHandler.Create)
		router.Get("/api/v1/fitness/measurements/{id}", fitnessHandler.Get)
		router.Put("/api/v1/fitness/measurements/{id}", fitnessHandler.Update)
		router.Delete("/api/v1/fitness/measurements/{id}", fitnessHandler.Delete)
		router.Get("/api/v1/fitness/workouts", workoutHandler.List)
		router.Post("/api/v1/fitness/workouts", workoutHandler.Create)
		router.Get("/api/v1/fitness/workouts/{id}", workoutHandler.Get)
		router.Put("/api/v1/fitness/workouts/{id}", workoutHandler.Update)
		router.Delete("/api/v1/fitness/workouts/{id}", workoutHandler.Delete)
		router.Post("/api/v1/fitness/workouts/{id}/sets", workoutHandler.AddSet)
		router.Get("/api/v1/fitness/exercises", workoutHandler.ListExercises)
		router.Post("/api/v1/fitness/exercises", workoutHandler.CreateExercise)
		router.Get("/api/v1/fitness/running/summary", workoutHandler.RunningSummary)
	})

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "address", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	shutdownContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	case <-shutdownContext.Done():
		logger.Info("shutdown signal received")
	}

	shutdownDeadline, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownDeadline); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("http server stopped")
}
