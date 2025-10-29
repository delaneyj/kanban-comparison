package web

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/CAFxX/httpcompression"
	"github.com/delaneyj/toolbelt"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func RunBlocking(ctx context.Context, db *toolbelt.Database, port int) error {
	compression, err := httpcompression.DefaultAdapter()
	if err != nil {
		return fmt.Errorf("create compression adapter: %w", err)
	}

	r := chi.NewRouter()
	r.Use(middleware.Recoverer, compression)

	r.Handle("/static/*", StaticHandler())

	addr := fmt.Sprintf(":%d", port)
	srv := &http.Server{Addr: addr, Handler: r}
	go func() {
		<-ctx.Done()
		_ = srv.Shutdown(context.Background())
	}()

	log.Printf("Datastar Kanban running on http://localhost%s", addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}

	return nil
}
