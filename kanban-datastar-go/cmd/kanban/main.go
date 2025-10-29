package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/delaneyj/kanban-comparison/kanban-datastar-go/sql"
	"github.com/delaneyj/kanban-comparison/kanban-datastar-go/web"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatalf("error: %v", err)
	}
}

func run(ctx context.Context) error {
	root, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get working directory: %w", err)
	}

	db, err := sql.NewDatabase(context.Background(), root)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	portStr := os.Getenv("PORT")
	if portStr == "" {
		portStr = "7331"
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return fmt.Errorf("parse PORT %q: %w", portStr, err)
	}

	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	return web.RunBlocking(ctx, db, port)
}
