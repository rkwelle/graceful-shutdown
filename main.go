package main

import (
	"context"
	"fmt"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

var wg sync.WaitGroup

func main() {
	srv := &http.Server{
		Addr:    ":8080",
		Handler: routes(),
	}

	fmt.Println("Server is running on http://localhost:8080")
	go func() {
		if err := srv.ListenAndServe(); err != nil {
			fmt.Printf("Server error: %v\n", err)
		}
	}()

	shutdown, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-shutdown.Done()

	fmt.Println("\nShutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		fmt.Printf("Shutdown error: %v\n", err)
	}
	fmt.Println("Server gracefully stopped")

	fmt.Println("Waiting for goroutines to complete...")
	wg.Wait()
	fmt.Println("All goroutines completed. Exiting.")
}
