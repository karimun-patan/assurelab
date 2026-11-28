package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func (app *application) serve() error {
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", app.config.Port),
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		ErrorLog:     slog.NewLogLogger(app.logger.Handler(), slog.LevelError),
	}

	shutdownErrChan := make(chan error)
	go func() {
		quit := make(chan os.Signal, 1)

		// os.Interrupt:    handles SIGINT (Ctrl+C)
		// syscall.SIGTERM: handles orchestration shutdowns
		signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

		// Read the signal from the quit chan,
		// this will block until a signal is recieved.
		s := <-quit

		app.logger.Warn("shutting down server", "signal", s.String())

		// create a context with a 30sec timeout.
		ctx, cancel := context.WithTimeout(
			context.Background(), 30*time.Second,
		)

		defer cancel()

		shutdownErrChan <- srv.Shutdown(ctx)
	}()

	app.logger.Info("starting server", "addr", srv.Addr, "env", app.config.Env)

	err := srv.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	err = <-shutdownErrChan
	if err != nil {
		return err
	}

	app.logger.Info("stopped server", "addr", srv.Addr)
	return nil
}
