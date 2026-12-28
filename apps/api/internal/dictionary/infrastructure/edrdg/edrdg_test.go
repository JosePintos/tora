package edrdg

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const maxBytes = 10

// covers: spec 0009 AC-6
func TestFetch(t *testing.T) {
	plain := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("followed a redirect to plain HTTP")
	}))
	defer plain.Close()
	elsewhere := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("followed a redirect to another host")
	}))
	defer elsewhere.Close()

	body := func(content string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, content) }
	}
	redirect := func(to string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, to, http.StatusFound) }
	}

	for _, tt := range []struct {
		name    string
		handler http.HandlerFunc
		want    string
		wantErr error
	}{
		{"exactly the limit", body(strings.Repeat("a", maxBytes)), strings.Repeat("a", maxBytes), nil},
		{"one byte too many", body(strings.Repeat("a", maxBytes+1)), "", ErrTooLarge},
		{"missing", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) }, "", ErrStatus},
		{"broken", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusInternalServerError) }, "", ErrStatus},
		{"cut off", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "9")
			_, _ = io.WriteString(w, "half")
		}, "", io.ErrUnexpectedEOF},
		{"a redirect to plain HTTP", redirect(plain.URL), "", ErrRedirect},
		{"a redirect to another host", redirect(elsewhere.URL), "", ErrRedirect},
		{"a redirect on the same host", redirect("/moved"), "moved", nil},
		{"redirects that never end", redirect("/file"), "", ErrRedirect},
		{"marked as packed on the way", func(w http.ResponseWriter, _ *http.Request) {
			// The bytes must stay as they are, even with this header.
			w.Header().Set("Content-Encoding", "gzip")
			_, _ = io.WriteString(w, "packed")
		}, "packed", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) {
				if got := r.Header.Get("User-Agent"); got != userAgent {
					t.Errorf("User-Agent = %q", got)
				}
				tt.handler(w, r)
			})
			mux.HandleFunc("/moved", body("moved"))
			server := httptest.NewTLSServer(mux)
			defer server.Close()

			got, err := newClient(server.URL+"/file", server.Client().Transport.(*http.Transport)).Fetch(context.Background(), maxBytes)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Fetch() error = %v, want %v", err, tt.wantErr)
			}
			if string(got) != tt.want {
				t.Errorf("Fetch() = %q, want %q", got, tt.want)
			}
		})
	}
}

// covers: spec 0010 AC-18. The addresses decide what every user reads, so they must
// stay on EDRDG's site, on HTTPS.
func TestAddresses(t *testing.T) {
	for client, file := range map[*Client]string{NewWords(): "JMdict_e.gz", NewKanji(): "kanjidic2.xml.gz"} {
		if want := "https://www.edrdg.org/pub/Nihongo/" + file; client.address != want {
			t.Errorf("address = %q, want %q", client.address, want)
		}
	}
}
