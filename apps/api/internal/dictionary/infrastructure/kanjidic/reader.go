// Package kanjidic reads the KANJIDIC2 file. It is the only place that knows its
// format, which is described at the top of the file itself.
//
// It reads only the kanji, their Japanese readings and their English meanings. The
// file also has SKIP codes, whose own terms forbid commercial use: never read or
// store them.
package kanjidic

import (
	"bufio"
	"compress/gzip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

var (
	ErrNotKanjidic = errors.New("not a KANJIDIC2 file")
	ErrNoDate      = errors.New("the kanji file doesn't say when it was created")
	ErrCutOff      = errors.New("the file ends before </kanjidic2>")
)

// Reader reads a KANJIDIC2 file one kanji at a time.
type Reader struct {
	xml  *xml.Decoder
	date time.Time
}

// New opens a KANJIDIC2 file, packed with gzip or not, and reads its header.
//
// Every error of New and Next is ErrNotKanjidic, ErrNoDate or ErrCutOff, so reading
// the same content again can't help. Give it content that is already here: a
// connection that drops would look like a bad file.
func New(file io.Reader) (*Reader, error) {
	buffered := bufio.NewReader(file)
	content := io.Reader(buffered)
	// The first two bytes of every gzip file.
	if start, err := buffered.Peek(2); err == nil && start[0] == 0x1f && start[1] == 0x8b {
		unpacked, err := gzip.NewReader(buffered)
		if err != nil {
			return nil, fmt.Errorf("unpack: %w", contentError(err))
		}
		content = unpacked
	}

	r := &Reader{xml: xml.NewDecoder(content)}
	if err := r.readTop(); err != nil {
		return nil, err
	}
	return r, nil
}

// Date is the day that this version of the file was made.
func (r *Reader) Date() time.Time { return r.date }

// readTop reads the root tag and the header, which come before the first kanji.
func (r *Reader) readTop() error {
	root, err := r.nextStart()
	if err != nil {
		// Whatever this is, nothing says yet that it is a KANJIDIC2 file.
		return fmt.Errorf("%w: %w", ErrNotKanjidic, err)
	}
	if root == nil || root.Name.Local != "kanjidic2" {
		return fmt.Errorf("%w: it doesn't start with <kanjidic2>", ErrNotKanjidic)
	}

	start, err := r.nextStart()
	if err != nil {
		return contentError(err)
	}
	if start == nil || start.Name.Local != "header" {
		return ErrNoDate
	}
	var header struct {
		Date string `xml:"date_of_creation"`
	}
	if err := r.xml.DecodeElement(&header, start); err != nil {
		return fmt.Errorf("read the header: %w", contentError(err))
	}
	r.date, err = time.Parse(time.DateOnly, strings.TrimSpace(header.Date))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNoDate, err)
	}
	return nil
}

// nextStart returns the next opening tag, or nil at the closing tag around it.
func (r *Reader) nextStart() (*xml.StartElement, error) {
	for {
		token, err := r.xml.Token()
		if err != nil {
			return nil, err
		}
		switch token := token.(type) {
		case xml.StartElement:
			return &token, nil
		case xml.EndElement:
			return nil, nil
		}
	}
}

// Next returns the next kanji, or io.EOF after the last one. It returns io.EOF only
// once the whole file proved to be complete.
func (r *Reader) Next() (*domain.Kanji, error) {
	start, err := r.nextStart()
	if err != nil {
		return nil, contentError(err)
	}
	if start == nil {
		// </kanjidic2>: the decoder already checked that the tags match.
		return nil, r.readToEnd()
	}
	if start.Name.Local != "character" {
		return nil, fmt.Errorf("%w: unexpected <%s>", ErrNotKanjidic, start.Name.Local)
	}
	var raw rawCharacter
	if err := r.xml.DecodeElement(&raw, start); err != nil {
		return nil, fmt.Errorf("read kanji after %d bytes: %w", r.xml.InputOffset(), contentError(err))
	}
	if !domain.IsKanji(raw.Literal) {
		return nil, fmt.Errorf("%w: %q isn't one kanji", ErrNotKanjidic, raw.Literal)
	}
	return raw.toDomain(), nil
}

// readToEnd reads what follows the last tag. Gzip compares its checksum only at
// the very end.
func (r *Reader) readToEnd() error {
	for {
		if _, err := r.xml.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				return io.EOF
			}
			return contentError(err)
		}
	}
}

// contentError names what is wrong with the content. The decoder reports a file
// that ends too soon as a syntax error, and gzip as an unexpected end.
func contentError(err error) error {
	var syntax *xml.SyntaxError
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.As(err, &syntax) && syntax.Msg == "unexpected EOF" {
		// Without the original error, which may be io.EOF: a caller of Next would
		// take that for the normal end of the file.
		return ErrCutOff
	}
	return fmt.Errorf("%w: %w", ErrNotKanjidic, err)
}

// rawCharacter names only what Tora keeps, so the decoder drops the rest.
type rawCharacter struct {
	Literal string `xml:"literal"`
	Groups  []struct {
		Readings []struct {
			Type string `xml:"r_type,attr"`
			Text string `xml:",chardata"`
		} `xml:"reading"`
		Meanings []struct {
			// Language is empty for English.
			Language string `xml:"m_lang,attr"`
			Text     string `xml:",chardata"`
		} `xml:"meaning"`
	} `xml:"reading_meaning>rmgroup"`
}

func (c rawCharacter) toDomain() *domain.Kanji {
	kanji := &domain.Kanji{Literal: c.Literal}
	for _, group := range c.Groups {
		for _, reading := range group.Readings {
			switch text := strings.TrimSpace(reading.Text); {
			case text == "":
			case reading.Type == "ja_on":
				kanji.On = append(kanji.On, text)
			case reading.Type == "ja_kun":
				kanji.Kun = append(kanji.Kun, text)
			}
		}
		for _, meaning := range group.Meanings {
			if text := strings.TrimSpace(meaning.Text); text != "" && (meaning.Language == "" || meaning.Language == "en") {
				kanji.Meanings = append(kanji.Meanings, text)
			}
		}
	}
	return kanji
}

var _ ports.KanjiSource = (*Reader)(nil)
