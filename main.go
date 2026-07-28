// Command workout-api is a small REST API demonstrating idiomatic Go design
// patterns: repository, factory, strategy, observer, service layer, dependency
// injection, functional options, and middleware.
//
// This file is the "composition root": the one place that knows about every
// concrete type and wires them together. Everything below depends on
// interfaces, not on each other.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"workout-api/internal/api"
	"workout-api/internal/config"
	"workout-api/internal/events"
	"workout-api/internal/onerm"
	"workout-api/internal/repository"
	"workout-api/internal/service"
)

func main() {
	cfg := config.Load()

	// FACTORY: build the repositories for the configured backend.
	repos, err := repository.New(repository.Backend(cfg.Backend))
	if err != nil {
		log.Fatalf("repository init: %v", err)
	}
	repository.Seed(repos)

	// STRATEGY: pick the 1RM formula from config.
	formula := onerm.FromName(cfg.OneRM)

	// OBSERVER: subscribe reactions to domain events. Adding another subscriber
	// (e.g. push notifications) needs no change to the service that emits them.
	pub := events.NewPublisher()
	pub.Subscribe(events.PersonalRecord, events.HandlerFunc(func(e events.Event) {
		log.Printf("PR! %s", e.Message)
	}))

	// SERVICE LAYER with DEPENDENCY INJECTION of everything above.
	svc := service.New(repos, formula, pub)

	// FUNCTIONAL OPTIONS: configure the server without a giant constructor.
	handler := api.NewServer(svc, api.WithLogger(log.Default()))

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 0, // allow long-lived SSE timer streams
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("workout-api listening on http://localhost:%s (store=%s, 1rm=%s)",
			cfg.Port, cfg.Backend, formula.Name())
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
