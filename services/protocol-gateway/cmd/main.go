// Command protocol-gateway — SMB (Samba/VFS) and NFS (Ganesha/FSAL) front-ends.
//
// Part of NebulaFiles (https://github.com/MaheshBhairi2315/nebula-files).
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const serviceName = "protocol-gateway"

func main() {
	mux := http.NewServeMux()
	// Liveness/readiness probes.
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"service":"protocol-gateway","status":"ok"}`))
	})
	// Prometheus metrics are wired in internal/ during implementation (see issues).
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	addr := ":" + getenv("PORT", "8083")
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			panic(err)
		}
	}()

	// TODO(#impl): bootstrap service dependencies — see GitHub issues for protocol-gateway.

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
