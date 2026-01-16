package handlers

import (
  "encoding/json"
  "errors"
  "net/http"
  "time"

  "github.com/go-chi/chi/v5"

  "github.com/yourname/personal-event-store/services/api/internal/config"
  "github.com/yourname/personal-event-store/services/api/internal/store"
  "github.com/yourname/personal-event-store/services/api/internal/types"
)

type Handlers struct {
  st  store.Store
  cfg *config.Config
}

func New(st store.Store, cfg *config.Config) *Handlers {
  return &Handlers{st: st, cfg: cfg}
}

func (h *Handlers) PostEvent(w http.ResponseWriter, r *http.Request) {
  userID, err := h.userIDFromRequest(r)
  if err != nil {
    http.Error(w, err.Error(), http.StatusUnauthorized)
    return
  }

  var in types.EventInput
  if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
    http.Error(w, "invalid json", http.StatusBadRequest)
    return
  }
  if in.Category == "" || in.Metric == "" || in.TS == "" {
    http.Error(w, "category, metric, ts are required", http.StatusBadRequest)
    return
  }
  if _, err := time.Parse(time.RFC3339, in.TS); err != nil {
    http.Error(w, "ts must be RFC3339", http.StatusBadRequest)
    return
  }

  item, err := h.st.PutEvent(r.Context(), userID, in)
  if err != nil {
    http.Error(w, "failed to store event", http.StatusInternalServerError)
    return
  }

  writeJSON(w, http.StatusCreated, item)
}

func (h *Handlers) GetEvents(w http.ResponseWriter, r *http.Request) {
  userID, err := h.userIDFromRequest(r)
  if err != nil {
    http.Error(w, err.Error(), http.StatusUnauthorized)
    return
  }

  category := chi.URLParam(r, "category")
  metric := chi.URLParam(r, "metric")
  if category == "" || metric == "" {
    http.Error(w, "category and metric are required", http.StatusBadRequest)
    return
  }

  from := r.URL.Query().Get("from")
  to := r.URL.Query().Get("to")
  limit := r.URL.Query().Get("limit")

  out, err := h.st.QueryMetric(r.Context(), userID, category, metric, from, to, limit)
  if err != nil {
    http.Error(w, "failed to query events", http.StatusInternalServerError)
    return
  }

  writeJSON(w, http.StatusOK, map[string]any{
    "items": out,
  })
}

func (h *Handlers) userIDFromRequest(r *http.Request) (string, error) {
  // Local dev: accept X-User-Id when DEV_MODE=true
  if h.cfg.DevMode {
    uid := r.Header.Get("X-User-Id")
    if uid == "" {
      return "", errors.New("missing X-User-Id (dev mode)")
    }
    return uid, nil
  }

  // TODO (AWS): extract from JWT claims validated by API Gateway authorizer.
  // For now, require a header so you can still run locally with DEV_MODE=false if desired.
  uid := r.Header.Get("X-User-Id")
  if uid == "" {
    return "", errors.New("unauthorized")
  }
  return uid, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
  w.Header().Set("Content-Type", "application/json")
  w.WriteHeader(code)
  _ = json.NewEncoder(w).Encode(v)
}
