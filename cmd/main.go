package main

import (
	"WB_test/internal/cache"
	"WB_test/internal/orders/delivery"
	"WB_test/internal/orders/repo"
	"WB_test/kafka/consumer"
	"WB_test/kafka/handler"
	"WB_test/kafka/producer"
	"context"
	"database/sql"
	"github.com/gorilla/mux"
	_ "github.com/jackc/pgx/v5/stdlib"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func main() {
	logger := setupLogger()
	db, err := sql.Open("pgx", "host=postgres port=5432 user=user password=user dbname=orders sslmode=disable")
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	kafkaHandler := handler.NewOrderHandler(db)

	go consumer.StartKafkaReader(kafkaHandler, logger, ctx)
	go producer.StartKafkaWriter(ctx)

	ordersRepo := repo.NewOrderImpl(db)
	cache1 := cache.NewCache(time.Second*30, ctx, ordersRepo)
	ordersHandler := delivery.NewOrdersHandler(ordersRepo, logger, cache1)

	router := mux.NewRouter()
	router.HandleFunc("/orders/{id}", ordersHandler.GetOrderByID).Methods("GET")
	router.PathPrefix("/").Handler(http.FileServer(http.Dir("./web")))

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil {
			logger.Error("Failed to serve HTTP", "error", err)
			os.Exit(1)
		}
		logger.Info("HTTP server listening on port 8080")
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	logger.Info("Shutting down HTTP server...")
	if err := httpServer.Shutdown(context.Background()); err != nil {
		logger.Error("HTTP server shutdown failed", "error", err)
		os.Exit(1)
	}
	logger.Info("HTTP server gracefully stopped")
}

func setupLogger() *slog.Logger {
	levelEnv := os.Getenv("LOG_LEVEL")
	logLevel := slog.LevelDebug
	if level, err := strconv.Atoi(levelEnv); err == nil {
		logLevel = slog.Level(level)
	}

	handler := slog.NewTextHandler(
		os.Stdout,
		&slog.HandlerOptions{
			Level: logLevel,
		},
	)

	return slog.New(handler)
}
