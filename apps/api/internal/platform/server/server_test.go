package server

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/resolvers"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
)

func newTestServer() *Server {
	cfg := &config.Config{Server: config.ServerConfig{Port: "9999"}}
	return New(cfg, resolvers.New(&bootstrap.Container{}), slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
}

// Go's http.Server has no timeouts by default, so a client that sends or reads
// very slowly can hold a connection open forever. This guards against one of
// them being dropped by accident.
func TestNew_SetsEveryTimeout(t *testing.T) {
	srv := newTestServer().Server

	timeouts := map[string]int64{
		"ReadHeaderTimeout": int64(srv.ReadHeaderTimeout),
		"ReadTimeout":       int64(srv.ReadTimeout),
		"WriteTimeout":      int64(srv.WriteTimeout),
		"IdleTimeout":       int64(srv.IdleTimeout),
	}
	for name, value := range timeouts {
		if value <= 0 {
			t.Errorf("%s is not set: a slow client could hold a connection open forever", name)
		}
	}
}

// The timeouts nest: headers must arrive before the whole request is read, and
// the request must be read before the response deadline. A ReadTimeout shorter
// than ReadHeaderTimeout would make the header limit meaningless, and a
// WriteTimeout shorter than ReadTimeout would cut off responses to requests
// that were still allowed to upload.
func TestNew_TimeoutsNestInRequestOrder(t *testing.T) {
	srv := newTestServer().Server

	if srv.ReadHeaderTimeout > srv.ReadTimeout {
		t.Errorf("ReadHeaderTimeout (%v) must not exceed ReadTimeout (%v)", srv.ReadHeaderTimeout, srv.ReadTimeout)
	}
	if srv.ReadTimeout > srv.WriteTimeout {
		t.Errorf("ReadTimeout (%v) must not exceed WriteTimeout (%v)", srv.ReadTimeout, srv.WriteTimeout)
	}
}

func TestNew_ListensOnTheConfiguredPort(t *testing.T) {
	srv := newTestServer().Server

	if srv.Addr != ":9999" {
		t.Fatalf("Addr = %q, want %q", srv.Addr, ":9999")
	}
}
