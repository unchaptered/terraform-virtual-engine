package dashboard

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// Handler serves the static dashboard app and the generated resources JSON.
func Handler(resourcesPath string, appDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/resources.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		http.ServeFile(w, r, resourcesPath)
	})
	mux.Handle("/", http.FileServer(http.Dir(appDir)))
	return mux
}

// Serve starts the dashboard HTTP server and blocks until the context is done or the server fails.
func Serve(ctx context.Context, addr string, resourcesPath string, appDir string) error {
	server := &http.Server{
		Addr:              addr,
		Handler:           Handler(resourcesPath, appDir),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return ctx.Err()
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return fmt.Errorf("serve dashboard: %w", err)
	}
}
