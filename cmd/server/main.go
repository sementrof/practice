package main

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	apphttp "practice/taskflow/internal/http"

	"practice/taskflow/internal/config"
	"practice/taskflow/internal/repository/postgres"
	"practice/taskflow/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.Database)
	if err != nil {
		log.Fatalf("connect to db: %v", err)
	}
	defer pool.Close()

	templates, err := template.ParseGlob("web/templates/*.html")
	if err != nil {
		log.Fatalf("parse templates: %v", err)
	}

	taskRepo := postgres.NewTaskRepository(pool)
	taskSvc := service.NewTaskService(taskRepo)
	handler := apphttp.NewHandler(taskSvc, templates)

	mux := http.NewServeMux()
	mux.HandleFunc("/", handler.Home)
	mux.HandleFunc("/api/tasks", handler.Tasks)
	mux.HandleFunc("/api/tasks/", handler.TaskByID)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("server started on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
