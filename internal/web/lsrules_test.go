package web

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/acidghost/hetdns/internal/buildinfo"
	"github.com/acidghost/hetdns/internal/config"
	"github.com/acidghost/hetdns/internal/status"
)

func TestLittleSnitchSubscription(t *testing.T) {
	t.Parallel()

	cfg, err := config.Parse([]byte(`{"lsrules_source": "s",` + webTestConfiguration[1:]))
	if err != nil {
		t.Fatal(err)
	}
	store := status.New(buildinfo.New("test", "commit", "now"), cfg, 2)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	server, err := New(":0", store, logger, cfg.LSRulesSource)
	if err != nil {
		t.Fatal(err)
	}

	check := func(method string, wantStatus int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, "/hetdns.lsrules", nil)
		response := httptest.NewRecorder()
		server.http.Handler.ServeHTTP(response, request)
		if response.Code != wantStatus {
			t.Fatalf("%s: status = %d, want %d; body = %s", method, response.Code, wantStatus, response.Body)
		}
		return response
	}

	check(http.MethodPost, http.StatusMethodNotAllowed)
	check(http.MethodGet, http.StatusServiceUnavailable)

	for _, address := range []string{"93.184.216.34", "93.184.216.35"} {
		store.SourceResult("s", address, 0, nil)
		response := check(http.MethodGet, http.StatusOK)
		if response.Header().Get("Content-Type") != "application/json; charset=utf-8" ||
			response.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected headers: %v", response.Header())
		}

		var group struct {
			Name  string
			Rules []map[string]string
		}
		if err := json.NewDecoder(response.Body).Decode(&group); err != nil {
			t.Fatal(err)
		}
		wantRule := map[string]string{
			"action":           "allow",
			"direction":        "outgoing",
			"process":          "identifier.AG92C3PT77/com.superlogical.rex.server",
			"protocol":         "udp",
			"remote-addresses": address,
		}
		if group.Name == "" || len(group.Rules) != 1 || !maps.Equal(group.Rules[0], wantRule) {
			t.Fatalf("unexpected rule group: %+v", group)
		}
	}

	store.SourceResult("s", "", 0, errors.New("fetch failed"))
	check(http.MethodGet, http.StatusServiceUnavailable)
	store.SourceResult("s", "192.168.1.1", 0, nil)
	check(http.MethodGet, http.StatusServiceUnavailable)
}
