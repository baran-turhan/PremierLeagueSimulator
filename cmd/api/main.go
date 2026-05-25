package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"premierleaguesimulator/internal/handler"
	"premierleaguesimulator/internal/repository"
	"premierleaguesimulator/internal/service"
)

func main() {
	appPort := envOrDefault("APP_PORT", "8080")
	predictionIterations := envAsIntOrDefault("PREDICTION_ITERATIONS", 10000)

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		mustEnv("DB_USER"),
		mustEnv("DB_PASSWORD"),
		mustEnv("DB_HOST"),
		mustEnv("DB_PORT"),
		mustEnv("DB_NAME"),
	)

	db, err := openDBWithRetry(dsn, 30, 2*time.Second)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	var teamRepo repository.TeamReader = repository.NewTeamRepository(db)
	seasonRepo := repository.NewSeasonRepository(db)
	var seasonReader repository.SeasonReader = seasonRepo
	var seasonWriter repository.SeasonWriter = seasonRepo

	matchRepo := repository.NewMatchRepository(db)
	var matchReader repository.MatchReader = matchRepo
	var matchWriter repository.MatchWriter = matchRepo

	standingRepo := repository.NewStandingRepository(db)
	var standingWriter repository.StandingWriter = standingRepo

	simulationEngine := service.NewWeightedSimulationEngine(time.Now().UnixNano())
	standingService := service.NewStandingService(teamRepo, matchReader, standingWriter)
	leagueService := service.NewLeagueService(
		teamRepo,
		seasonReader,
		seasonWriter,
		matchReader,
		matchWriter,
		standingService,
		simulationEngine,
	)
	matchService := service.NewMatchService(seasonReader, seasonWriter, matchReader, matchWriter, standingService)
	predictionService := service.NewPredictionService(
		seasonReader,
		teamRepo,
		matchReader,
		simulationEngine,
		predictionIterations,
	)

	leagueHandler := handler.NewLeagueHTTPHandler(leagueService, predictionService)
	matchHandler := handler.NewMatchHTTPHandler(matchService)
	swaggerHandler := handler.NewSwaggerHTTPHandler()
	router := handler.NewRouter(leagueHandler, matchHandler, swaggerHandler)

	httpServer := &http.Server{
		Addr:              ":" + appPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("listening on :%s", appPort)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		log.Fatalf("http server failed: %v", err)
	case sig := <-shutdownSignal:
		log.Printf("received signal %s; shutting down", sig.String())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

// openDBWithRetry establishes a PostgreSQL connection and retries ping failures.
func openDBWithRetry(dsn string, attempts int, delay time.Duration) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("sql open failed: %w", err)
	}

	var pingErr error
	for i := 0; i < attempts; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		pingErr = db.PingContext(ctx)
		cancel()
		if pingErr == nil {
			return db, nil
		}
		time.Sleep(delay)
	}

	_ = db.Close()
	return nil, fmt.Errorf("database ping failed after %d attempts: %w", attempts, pingErr)
}

func mustEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("missing required environment variable: %s", key)
	}
	return value
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func envAsIntOrDefault(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
