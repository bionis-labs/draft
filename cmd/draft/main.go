package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/bionis-labs/draft/bridges"
	"github.com/bionis-labs/draft/config"
	"github.com/bionis-labs/draft/drivers/desktop"
	"github.com/bionis-labs/draft/drivers/logfile"
	"github.com/bionis-labs/draft/drivers/system"
	"github.com/bionis-labs/draft/frontend"
)

func main() {
	if err := run(); err != nil {
		slog.Error("draft stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	logger, closeLog := newLogger(cfg)
	defer closeLog()

	draft, err := bridges.New(cfg, logger)
	if err != nil {
		return err
	}

	assets, err := frontend.Assets()
	if err != nil {
		return fmt.Errorf("frontend assets: %w", err)
	}
	return desktop.Run(desktop.Options{
		Capture:   draft.Capture,
		Notebook:  draft.Notebook,
		Trash:     draft.Trash,
		Files:     draft.Files,
		Settings:  draft.Settings,
		Themes:    draft.Themes,
		Transform: draft.Transform,
		Assets:    assets,
		Logger:    logger,
	})
}

const logKeepDays = 7

func newLogger(cfg config.Config) (*slog.Logger, func()) {
	options := &slog.HandlerOptions{Level: cfg.LogLevel}
	file, err := logfile.Open(cfg.LogsDir(), logKeepDays, system.Now)
	if err != nil {
		logger := slog.New(slog.NewTextHandler(os.Stderr, options))
		logger.Warn("log file not opened, logging to stderr only", "error", err)
		return logger, func() {}
	}
	logger := slog.New(slog.NewTextHandler(io.MultiWriter(file, os.Stderr), options))
	logger.Info("draft starting", "logs", cfg.LogsDir(), "keepDays", logKeepDays, "pid", os.Getpid())
	return logger, func() { _ = file.Close() }
}
