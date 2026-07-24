package main

import (
	handlers "karhub/internal/handler"
	partRepo "karhub/internal/repository/part"
	"karhub/internal/server"
	part "karhub/internal/usecase/part"
	"karhub/pkg/config"
	"karhub/pkg/postgres"
	"karhub/pkg/telemetry"
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	telemetry.InitMetrics()

	http.Handle("/metrics", promhttp.Handler())

	go http.ListenAndServe(":9091", nil)

	server.NewServer(injectDependency()).Start()

}

func injectDependency() (server.Handler, string, time.Duration) {
	cfg := config.LoadConfig()
	timeout, err := time.ParseDuration(cfg.ApiTimeout)
	if err != nil {
		log.Fatal("Could not parse timeout", err)
	}

	db := postgres.Connect(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName)
	postgres.Migrate(db)
	querier := postgres.NewQuerier(db)
	repoSql := partRepo.NewRepo(querier)
	usecase := part.NewPart(repoSql)
	usecaseWithDecorator := part.NewPartDecorator(usecase)
	return handlers.NewHandler(usecaseWithDecorator), cfg.ServerPort, timeout
}
