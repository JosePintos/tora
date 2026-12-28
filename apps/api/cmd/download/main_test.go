package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/aws/aws-lambda-go/lambda"
)

type publisher struct {
	content []byte
	err     error
}

func (p publisher) Fetch(context.Context, int64) ([]byte, error) { return p.content, p.err }

type files struct{}

func (files) Save(context.Context, string, []byte) error { return nil }

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC) }

// covers: spec 0009 AC-1. Through the Lambda library, with input that is ignored.
func TestHandle(t *testing.T) {
	var packed bytes.Buffer
	if err := gzip.NewWriter(&packed).Close(); err != nil {
		t.Fatal(err)
	}

	run := func(p publisher) ([]byte, error) {
		service := services.NewDownloadService(p, files{}, fixedClock{})
		return lambda.NewHandler(handle(service)).Invoke(context.Background(), []byte(`{"file":"other.gz"}`))
	}

	reply, err := run(publisher{content: packed.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	var got result
	if err := json.Unmarshal(reply, &got); err != nil {
		t.Fatal(err)
	}
	if got != (result{File: "updates/JMdict_e-2026-12-28.gz", Bytes: packed.Len()}) || !strings.Contains(string(reply), `"file":`) {
		t.Errorf("reply = %s", reply)
	}

	errNetwork := errors.New("the network is down")
	if _, err := run(publisher{err: errNetwork}); !errors.Is(err, errNetwork) {
		t.Errorf("error = %v, want %v", err, errNetwork)
	}
}
