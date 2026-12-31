package handlers

import (
	"encoding/json"
	"net/http"
	"os"
	"time"
)

var startTime = time.Now()

// Health is the health check service
type Health struct{}

// NewHealth returns a new instance of health service
func NewHealth() *Health {
	return &Health{}
}

// Handler reports process uptime and hostname
func (h *Health) Handler(w http.ResponseWriter, r *http.Request) {
	now := time.Now().UTC().Format(time.RFC3339Nano)
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	resp := map[string]interface{}{
		"status":    "pass",
		"version":   "1",
		"releaseId": "1.0.0-SNAPSHOT",
		"checks": map[string]interface{}{
			"uptime": []map[string]interface{}{
				{
					"componentType": "process",
					"observedValue": time.Since(startTime).Seconds(),
					"observedUnit":  "s",
					"status":        "pass",
					"time":          now,
				},
			},
			"hostname": []map[string]interface{}{
				{
					"componentId":   "hostname",
					"componentType": "system",
					"observedValue": hostname,
					"status":        "pass",
					"time":          now,
				},
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
