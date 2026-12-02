package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"notification-service/internal/config"
	"notification-service/internal/handlers"
	"notification-service/internal/router"
	"notification-service/internal/services"
	"notification-service/internal/telemetry"

	"go.uber.org/zap"
)

func main() {
	telemetryCtx, cancelTelemetry := context.WithTimeout(context.Background(), 10*time.Second)
	tracerProvider, err := telemetry.Init(telemetryCtx, "notification-service")
	cancelTelemetry()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize OpenTelemetry: %v\n", err)
	}
	if tracerProvider != nil {
		defer func() {
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := tracerProvider.Shutdown(shutdownCtx); err != nil {
				fmt.Fprintf(os.Stderr, "failed to shut down OpenTelemetry: %v\n", err)
			}
		}()
	}

	cfg := config.Load()
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	mongo, err := config.ConnectMongo(cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		logger.Fatal("failed to connect to MongoDB", zap.Error(err))
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mongo.Close(ctx); err != nil {
			logger.Error("failed to close MongoDB", zap.Error(err))
		}
	}()

	repository, err := services.NewMongoRepository(mongo.Database())
	if err != nil {
		logger.Fatal("failed to initialize notification collections", zap.Error(err))
	}
	email := services.NewSMTPEmailSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.EmailFrom)
	notificationService := services.NewNotificationService(repository, email)
	handler := handlers.NewNotificationHandler(notificationService)
	consumer, err := services.NewEventConsumer(
		cfg.KafkaBrokers,
		cfg.KafkaGroupID,
		cfg.KafkaClientID,
		[]string{cfg.TopicUserCreated, cfg.TopicAccountNotifications},
		cfg.KafkaDLQTopic,
		notificationService,
		logger,
	)
	if err != nil {
		logger.Fatal("failed to initialize Kafka consumer", zap.Error(err))
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	if consumer != nil {
		go consumer.Start(ctx)
		defer consumer.Close()
	}
	go runRetentionCleanup(ctx, notificationService, logger)

	server := router.New(handler, cfg.JWTSecret, cfg.AllowedOrigins, logger)
	logger.Info("notification service starting", zap.String("port", cfg.Port))
	httpServer := &http.Server{Addr: fmt.Sprintf(":%s", cfg.Port), Handler: server}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- httpServer.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			logger.Error("failed to shut down notification service", zap.Error(err))
		}
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("notification service stopped", zap.Error(err))
		}
	}
}

func runRetentionCleanup(ctx context.Context, service *services.NotificationService, logger *zap.Logger) {
	runCleanup := func() {
		cleanupCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		deleted, err := service.DeleteExpiredInApp(cleanupCtx, time.Now().UTC().AddDate(0, -6, 0))
		if err != nil {
			logger.Error("failed to delete expired in-app notifications", zap.Error(err))
			return
		}
		if deleted > 0 {
			logger.Info("deleted expired in-app notifications", zap.Int64("count", deleted))
		}
	}

	runCleanup()
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			runCleanup()
		}
	}
}
