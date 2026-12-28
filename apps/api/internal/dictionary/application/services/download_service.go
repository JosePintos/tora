package services

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
)

// MaxFileBytes is the largest dictionary file that is downloaded or loaded. The
// real one has about 11 MB.
const MaxFileBytes = 50 << 20

const (
	// maxUnpackedBytes stops a small file that unpacks to an endless one.
	maxUnpackedBytes = 500 << 20
	// downloadTime leaves the function that runs this a minute to report.
	downloadTime = 4 * time.Minute
)

// ErrDamaged is returned for a file that didn't arrive as it was published.
// Downloading it again can help.
var ErrDamaged = errors.New("the downloaded file is damaged")

// DownloadService saves the newest dictionary file, for a later load. It only
// checks that the file is whole. Whether it is a good dictionary is for the load
// to decide.
type DownloadService struct {
	publisher   ports.DictionaryPublisher
	files       ports.DictionaryFiles
	clock       ports.Clock
	maxUnpacked int64
}

func NewDownloadService(publisher ports.DictionaryPublisher, files ports.DictionaryFiles, clock ports.Clock) *DownloadService {
	return &DownloadService{publisher: publisher, files: files, clock: clock, maxUnpacked: maxUnpackedBytes}
}

// Download is the file that was saved.
type Download struct {
	// File is the name to load it by.
	File  string
	Bytes int
}

// Download saves nothing if it returns an error. A second download on the same
// day replaces the first.
func (s *DownloadService) Download(ctx context.Context) (*Download, error) {
	ctx, cancel := context.WithTimeout(ctx, downloadTime)
	defer cancel()

	content, err := s.publisher.Fetch(ctx, MaxFileBytes)
	if err != nil {
		return nil, fmt.Errorf("download the dictionary: %w", err)
	}
	if err := s.checkWhole(content); err != nil {
		return nil, err
	}

	name := "updates/JMdict_e-" + s.clock.Now().UTC().Format(time.DateOnly) + ".gz"
	if err := s.files.Save(ctx, name, content); err != nil {
		return nil, fmt.Errorf("save the dictionary file: %w", err)
	}
	return &Download{File: name, Bytes: len(content)}, nil
}

// checkWhole unpacks the file to nowhere. At its end gzip compares a checksum,
// which proves that nothing got lost or changed on the way.
func (s *DownloadService) checkWhole(content []byte) error {
	unpacked, err := gzip.NewReader(bytes.NewReader(content))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrDamaged, err)
	}
	size, err := io.Copy(io.Discard, io.LimitReader(unpacked, s.maxUnpacked+1))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrDamaged, err)
	}
	if size > s.maxUnpacked {
		return fmt.Errorf("%w: it unpacks to more than %d MB", ErrDamaged, s.maxUnpacked>>20)
	}
	return nil
}
