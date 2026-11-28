package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/bionis-labs/draft/bridges"
	"github.com/bionis-labs/draft/config"
	"github.com/bionis-labs/draft/drivers/desktop"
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
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))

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
