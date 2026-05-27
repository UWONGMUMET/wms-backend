package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"wms-backend/internal/handler"
	postgresInfra "wms-backend/internal/infrastructure/postgres"
	"wms-backend/internal/middleware"
	postgresRepo "wms-backend/internal/repository/postgres"
	userUsecase "wms-backend/internal/usecase/user"
	"wms-backend/pkg/jwt"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Failed to load .env file, relying on environment variables")
	}

	db, err := postgresInfra.NewPostgresDB(postgresInfra.Config{
		Host: getEnv("DB_HOST", "localhost"),
		Port: getEnv("DB_PORT", "5432"),
		User: getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "secret"),
		DBName: getEnv("DB_NAME", "wms_db"),
		SSLMode: getEnv("DB_SSLMODE", "disable"),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	jwtHelper := jwt.NewJWTHelper(
		getEnv("JWT_SECRET", "changeme-minimum-32-characters"),
		24,
		7,
	)

	userRepo := postgresRepo.NewUserRepository(db)
	userUC := userUsecase.NewUserUseCase(userRepo, jwtHelper)
	authMiddleware := middleware.NewAuthMiddleware(jwtHelper)
	userHandler := handler.NewUserHandler(userUC)

	engine := gin.New()

	r:= handler.NewRouter(engine, userHandler, authMiddleware)
	r.Setup()


	srv := &http.Server{
		Addr: ":" + getEnv("APP_PORT", "8080"),
		Handler: engine,
		ReadTimeout: 15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout: 60 * time.Second,
	}

	go func() {
		log.Printf("Server starting on port %s", getEnv("APP_PORT", "8080"))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30 * time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}

func getEnv(key, defaultValue string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultValue
}