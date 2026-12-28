// Package edrdg downloads the files of JMdict and KANJIDIC2 from the EDRDG, the
// group that makes them. It is the only place that knows the addresses.
package edrdg

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
)

// Both are packed with gzip, and EDRDG makes them every day. JMdict is the English
// edition.
const (
	wordsAddress = "https://www.edrdg.org/pub/Nihongo/JMdict_e.gz"
	kanjiAddress = "https://www.edrdg.org/pub/Nihongo/kanjidic2.xml.gz"
)

const userAgent = "Tora dictionary update"

var (
	ErrRedirect = errors.New("the server sent us to another address")
	ErrStatus   = errors.New("the server didn't send the file")
	ErrTooLarge = errors.New("the file is too large")
)

type Client struct {
	address string
	http    *http.Client
}

// NewWords returns a client for JMdict.
func NewWords() *Client { return newFixed(wordsAddress) }

// NewKanji returns a client for KANJIDIC2.
func NewKanji() *Client { return newFixed(kanjiAddress) }

func newFixed(address string) *Client {
	return newClient(address, http.DefaultTransport.(*http.Transport).Clone())
}

func newClient(address string, transport *http.Transport) *Client {
	// Otherwise Go may unpack the file on the way, and its checksum would be gone.
	transport.DisableCompression = true
	return &Client{address: address, http: &http.Client{
		Transport:     transport,
		CheckRedirect: checkRedirect,
	}}
}

// checkRedirect stays on the same host and on HTTPS. Go would also follow a
// redirect to plain HTTP, where anyone on the way could change the file.
func checkRedirect(next *http.Request, before []*http.Request) error {
	if next.URL.Scheme != "https" || next.URL.Host != before[0].URL.Host || len(before) >= 5 {
		return fmt.Errorf("%w: %s", ErrRedirect, next.URL.Redacted())
	}
	return nil
}

func (c *Client) Fetch(ctx context.Context, maxBytes int64) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.address, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", userAgent)

	response, err := c.http.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: HTTP %d", ErrStatus, response.StatusCode)
	}

	// One byte more than allowed tells a file that is too large from one that just
	// fits. Without it, the file would be cut and look whole here.
	content, err := io.ReadAll(io.LimitReader(response.Body, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read the reply: %w", err)
	}
	if int64(len(content)) > maxBytes {
		return nil, fmt.Errorf("%w: more than %d MB", ErrTooLarge, maxBytes>>20)
	}
	return content, nil
}

var _ ports.DictionaryPublisher = (*Client)(nil)
