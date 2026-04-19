package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/codersgyan/student-api/internal/config"
)

func main() {
	// Load config
	cfg := config.MustLoad()

	// Setup router
	router := http.NewServeMux()

	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome to student API"))
	})

	// Setup server
	server := http.Server{
		Addr:    cfg.HTTPServer.Addr,
		Handler: router,
	}
slog.Info("Starting server...")

	fmt.Printf("Server started on %s\n", cfg.HTTPServer.Addr)

//this line speacilly for when server stops exectue running codes

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt,syscall.SIGINT, syscall.SIGTERM)
	go func(){
	err := server.ListenAndServe()
	if err != nil {
		log.Fatalf("Failed to start server: %s", err.Error())
	}
	}()

	<-done

//graceful shutdown of server

	slog.Info("Server stopped gracefully")

	ctx,cancle := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancle()

err := server.Shutdown(ctx)

if err != nil{
	slog.Error("Failed to shutdown server gracefully: %s", err.Error())
}

slog.Info("Server shutdown gracefully")

}