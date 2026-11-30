package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"example.com/lecture/project/internal/traffic"
)

func main() {
	runtime.SetBlockProfileRate(1)
	runtime.SetMutexProfileFraction(1)

	http.HandleFunc("/convert", traffic.Convert)
	http.HandleFunc("/work", traffic.Work)
	http.HandleFunc("/alloc", traffic.Alloc)
	http.HandleFunc("/sleep", traffic.Sleep)
	http.HandleFunc("/contend", traffic.Contend)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})

	server := &http.Server{Addr: "127.0.0.1:8080", ReadHeaderTimeout: 3 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	done := make(chan error, 1)
	go func() {
		done <- server.ListenAndServe()
	}()
	log.Println("слушаю 127.0.0.1:8080")

	select {
	case err := <-done:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-ctx.Done():
		log.Println("жду текущие запросы")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("остановка сервера: %v", err)
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			log.Printf("сервер: %v", err)
		}
	}
	log.Println("сервер остановлен")
}
