package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	configyaml "github.com/shanth1/polygon/core/internal/adapters/config/yaml"
	"github.com/shanth1/polygon/core/internal/adapters/mobility"
	"github.com/shanth1/polygon/core/internal/adapters/propagation"
	runtimemock "github.com/shanth1/polygon/core/internal/adapters/runtime/mock"
	"github.com/shanth1/polygon/core/internal/adapters/transport/httpws"
	"github.com/shanth1/polygon/core/internal/app"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	configPath := flag.String("config", "../configs/scenario.example.yaml", "scenario YAML path")
	mode := flag.String("mode", "mock", "runtime mode")
	flag.Parse()
	if *mode != "mock" {
		return fmt.Errorf("runtime mode %q is not implemented", *mode)
	}

	scenario, err := configyaml.Load(*configPath)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	seed := time.Now().UnixNano()
	hub := httpws.NewHub()
	runtime := runtimemock.NewRuntime(hub, seed+1)
	service, err := app.NewSimulationService(
		scenario,
		runtime,
		mobility.NewRandomWalk(seed+2),
		propagation.NewDistance(),
		hub,
		seed+3,
	)
	if err != nil {
		return err
	}
	if err := service.Bootstrap(runCtx); err != nil {
		return err
	}
	engine := app.NewEngine(service, time.Duration(scenario.World.TickMs)*time.Millisecond)
	go engine.Run(runCtx)

	server := &http.Server{
		Addr:              *addr,
		Handler:           httpws.NewHandler(service, hub),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()
	log.Printf("polygon listening on %s", *addr)

	var runErr error
	select {
	case <-ctx.Done():
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			runErr = err
		}
	}
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := server.Shutdown(shutdownCtx); err != nil && runErr == nil {
		runErr = err
	}
	if err := service.Close(shutdownCtx); err != nil && runErr == nil {
		runErr = err
	}
	hub.Close()
	return runErr
}
