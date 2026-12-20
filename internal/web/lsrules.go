package web

import (
	"encoding/json"
	"net/http"

	"github.com/acidghost/hetdns/internal/source"
)

func (s *Server) lsRules(response http.ResponseWriter, sourceID string) {
	response.Header().Set("Cache-Control", "no-store")
	state, ok := s.store.Source(sourceID)
	address, err := source.ParseAddress([]byte(state.Address), source.Family(state.Family), false)
	if !ok || state.Error != "" || err != nil || address.Zone() != "" {
		http.Error(response, "public IP address unavailable", http.StatusServiceUnavailable)
		return
	}

	group := struct {
		Name        string              `json:"name"`
		Description string              `json:"description"`
		Rules       []map[string]string `json:"rules"`
	}{
		Name:        "hetdns Little Snitch rules",
		Description: "Allows Rex Server to reach the configured public IP over UDP.",
		Rules: []map[string]string{{
			"action":           "allow",
			"direction":        "outgoing",
			"process":          "identifier.AG92C3PT77/com.superlogical.rex.server",
			"protocol":         "udp",
			"remote-addresses": address.String(),
		}},
	}

	response.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(response).Encode(group); err != nil {
		s.logger.Error("encode Little Snitch rules response", "component", "web")
	}
}
