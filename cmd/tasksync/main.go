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

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/user/tasksync/internal/config"
	"github.com/user/tasksync/internal/db"
	"github.com/user/tasksync/internal/http/handlers"
	"github.com/user/tasksync/internal/http/middleware"
	"github.com/user/tasksync/internal/repositories"
	"github.com/user/tasksync/internal/services"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dbConn, err := db.Connect(ctx, cfg.DatabaseURL, cfg.DBMigrationsDir, cfg.DBMigrateUp)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}
	defer dbConn.Close()

	userRepo := repositories.NewUserRepository(dbConn.Pool)
	taskRepo := repositories.NewTaskRepository(dbConn.Pool)

	authService := services.NewAuthService(userRepo, cfg.JWTSecret)
	taskService := services.NewTaskService(taskRepo)

	authHandlers := handlers.NewAuthHandlers(authService)
	taskHandlers := handlers.NewTaskHandlers(taskService)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)

	r.Route("/api", func(r chi.Router) {
		r.Post("/register", authHandlers.Register)
		r.Post("/login", authHandlers.Login)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(cfg.JWTSecret))
			r.Post("/tasks", taskHandlers.Create)
			r.Get("/tasks", taskHandlers.List)
			r.Get("/tasks/{id}", taskHandlers.Get)
			r.Put("/tasks/{id}", taskHandlers.Update)
			r.Delete("/tasks/{id}", taskHandlers.Delete)
		})
	})

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("TaskSync listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")
	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	_ = srv.Shutdown(ctxShutdown)
}
