package controller

import (
	"ObjectStorage/controller/services"
	"ObjectStorage/model/storage"
	"ObjectStorage/utils/configuration"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func SignalsSetup() chan os.Signal {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)

	return stop
}

func ServerRoutine(server *http.Server, serverError chan error) {
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		serverError <- err
	}
}

func ServerLoop(store *storage.Storage) {
	stop := SignalsSetup()

	mux := http.NewServeMux()

	// Настраиваем маршруты для обработки HTTP-запросов
	mux.HandleFunc("POST /upload/{key}", func(w http.ResponseWriter, r *http.Request) {
		services.HandleUpload(w, r, store)
	})
	mux.HandleFunc("GET /download/{key}", func(w http.ResponseWriter, r *http.Request) {
		services.HandleDownload(w, r, store)
	})
	mux.HandleFunc("GET /list", func(w http.ResponseWriter, r *http.Request) {
		services.HandleList(w, r, store)
	})

	address := *configuration.GlobalConfig.ListenAddr +
		":" +
		strconv.Itoa(*configuration.NewEnvConfig().ListenPort)

	serverError := make(chan error, 1)
	server := &http.Server{
		Addr: address,
		Handler: mux,
	}

	log.Println("Сервер запущен на  " + address)
	go ServerRoutine(server, serverError)

	select {
	case <-stop:
		log.Println("Получен сигнал для остановки")
	case err := <-serverError:
		log.Printf("Ошибка сервера: %s\n", err)
	}

	// Начинаем graceful shutdown
    log.Println("Останавливаем сервер...")
    
    // Создаем контекст с таймаутом для graceful shutdown
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    
    // Останавливаем сервер
    if err := server.Shutdown(ctx); err != nil {
        log.Printf("Ошибка остановки сервера: %v\n", err)
    }
    
    log.Println("Сервер остановлен!")
}