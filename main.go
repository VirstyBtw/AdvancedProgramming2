package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"Assignment2/internal/api"
	"Assignment2/internal/model"
	"Assignment2/internal/queue"
	"Assignment2/internal/store"
	"Assignment2/internal/worker"
)

func main() {
	log.Println("Starting the server.")

	repo := store.NewRepository[string, *model.Task]()
	taskQueue := queue.NewQueue[string](100)
	stats := &worker.Stats{}

	pool := worker.NewPool(repo, taskQueue.Channel(), stats)
	pool.Start(2)

	stopMonitor := make(chan struct{})
	go worker.StartMonitor(stats, stopMonitor)

	apiHandler := api.NewAPI(repo, taskQueue, stats)
	mux := http.NewServeMux()
	apiHandler.Register(mux)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		log.Println("Server listening on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan
	log.Println("\nGot shutdown signal. Shutting down gracefully.")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}
	log.Println("HTTP server stopped.")

	taskQueue.Close()
	log.Println("Task queue closed.")

	close(stopMonitor)
	log.Println("Monitor stopped.")

	pool.Stop()
	log.Println("All workers stopped.")

	log.Println("Shutdown complete.")
}
