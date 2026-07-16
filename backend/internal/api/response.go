package api

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

type meta struct {
	Source      string `json:"source,omitempty"`
	DataAsOf    string `json:"dataAsOf,omitempty"`
	Freshness   string `json:"freshness,omitempty"`
	Coverage    string `json:"coverage,omitempty"`
	ModelStatus string `json:"modelStatus,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, data any, metadata *meta) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	response := map[string]any{"data": data}
	if metadata != nil {
		response["meta"] = metadata
	}
	_ = json.NewEncoder(w).Encode(response)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"code": code, "message": message}, nil)
}

func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}

func freshness(asOf *time.Time) string {
	if asOf == nil {
		return "unknown"
	}
	days := int(time.Since(*asOf).Hours() / 24)
	switch {
	case days <= 3:
		return "fresh"
	case days <= 10:
		return "delayed"
	default:
		return "stale"
	}
}
