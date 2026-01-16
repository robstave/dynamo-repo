package main

import (
  "log"
  "net/http"
  "os"
  "time"

  "github.com/go-chi/chi/v5"
  chimw "github.com/go-chi/chi/v5/middleware"

  "github.com/yourname/personal-event-store/services/api/internal/config"
  "github.com/yourname/personal-event-store/services/api/internal/handlers"
  "github.com/yourname/personal-event-store/services/api/internal/store"
)

func main() {
  cfg, err := config.Load()
  if err != nil {
    log.Fatalf("config: %v", err)
  }

  st, err := store.NewDynamoStore(cfg)
  if err != nil {
    log.Fatalf("store: %v", err)
  }

  r := chi.NewRouter()
  r.Use(chimw.RequestID)
  r.Use(chimw.RealIP)
  r.Use(chimw.Recoverer)
  r.Use(chimw.Timeout(15 * time.Second))

  r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("ok"))
  })

  h := handlers.New(st, cfg)

  r.Route("/events", func(r chi.Router) {
    r.Post("/", h.PostEvent)
    r.Get("/{category}/{metric}", h.GetEvents)
  })

  addr := cfg.ListenAddr
  if addr == "" {
    addr = ":8080"
  }
  log.Printf("listening on %s (devMode=%v)", addr, cfg.DevMode)

  srv := &http.Server{
    Addr:              addr,
    Handler:           r,
    ReadHeaderTimeout: 5 * time.Second,
  }

  if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
    log.Printf("server error: %v", err)
    os.Exit(1)
  }
}
