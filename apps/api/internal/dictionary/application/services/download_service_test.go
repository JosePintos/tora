package services

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

type mockPublisher struct {
	content []byte
	err     error
}

func (m mockPublisher) Fetch(ctx context.Context, maxBytes int64) ([]byte, error) {
	if _, ok := ctx.Deadline(); !ok {
		return nil, errors.New("the download has no time limit")
	}
	if maxBytes != 50*1024*1024 {
		return nil, errors.New("the limit isn't 50 MB")
	}
	return m.content, m.err
}

// mockFiles records what was saved.
type mockFiles struct {
	name    string
	content []byte
	err     error
}

func (m *mockFiles) Save(_ context.Context, name string, content []byte) error {
	m.name, m.content = name, content
	return m.err
}

func pack(t *testing.T, content []byte) []byte {
	t.Helper()
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err := writer.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return packed.Bytes()
}

// covers: spec 0009 AC-1, spec 0010 AC-18. The day is in UTC, also when the clock isn't.
func TestDownload(t *testing.T) {
	content := pack(t, []byte("a dictionary"))
	clock := &manualClock{now: time.Date(2026, 12, 29, 1, 0, 0, 0, time.FixedZone("Tokyo", 9*60*60))}

	for fileName, want := range map[string]string{
		WordsFile: "updates/JMdict_e-2026-12-28.gz",
		KanjiFile: "updates/kanjidic2-2026-12-28.xml.gz",
	} {
		files := &mockFiles{}

		got, err := NewDownloadService(mockPublisher{content: content}, fileName, files, clock).Download(context.Background())

		if err != nil || *got != (Download{File: want, Bytes: len(content)}) {
			t.Errorf("Download() = %+v, %v, want %s", got, err, want)
		}
		if files.name != want || !bytes.Equal(files.content, content) {
			t.Errorf("saved %d bytes as %q, want the file as it came as %s", len(files.content), files.name, want)
		}
	}
}

// covers: spec 0009 AC-6
func TestDownload_SavesNothingBad(t *testing.T) {
	const maxUnpacked = 1000
	whole := pack(t, []byte("a dictionary"))
	wrongChecksum := slices.Clone(whole)
	wrongChecksum[len(wrongChecksum)-6] ^= 0xff
	errNetwork := errors.New("the network is down")

	for _, tt := range []struct {
		name      string
		publisher mockPublisher
		want      error
	}{
		{"the download fails", mockPublisher{err: errNetwork}, errNetwork},
		{"nothing", mockPublisher{}, ErrDamaged},
		{"a web page", mockPublisher{content: []byte("<html>Sorry</html>")}, ErrDamaged},
		{"cut off", mockPublisher{content: whole[:len(whole)-3]}, ErrDamaged},
		{"a wrong checksum", mockPublisher{content: wrongChecksum}, ErrDamaged},
		{"unpacks to too much", mockPublisher{content: pack(t, make([]byte, maxUnpacked+1))}, ErrDamaged},
		{"unpacks to exactly the limit", mockPublisher{content: pack(t, make([]byte, maxUnpacked))}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := &mockFiles{}
			service := NewDownloadService(tt.publisher, WordsFile, files, &manualClock{})
			service.maxUnpacked = maxUnpacked

			_, err := service.Download(context.Background())

			if !errors.Is(err, tt.want) {
				t.Errorf("Download() error = %v, want %v", err, tt.want)
			}
			if saved := files.name != ""; saved != (tt.want == nil) {
				t.Errorf("saved = %v", saved)
			}
		})
	}
}

func TestDownload_SaveFails(t *testing.T) {
	errBucket := errors.New("no such bucket")
	service := NewDownloadService(mockPublisher{content: pack(t, nil)}, WordsFile, &mockFiles{err: errBucket}, &manualClock{})
	if got, err := service.Download(context.Background()); got != nil || !errors.Is(err, errBucket) {
		t.Errorf("Download() = %+v, %v, want %v", got, err, errBucket)
	}
}
