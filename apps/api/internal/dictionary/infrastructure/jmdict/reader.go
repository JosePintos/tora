// Package jmdict reads the JMdict dictionary file. It is the only place that
// knows its format, which is described at the top of the file itself.
package jmdict

import (
	"bufio"
	"compress/gzip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
)

var (
	ErrNotJMdict = errors.New("not a JMdict file")
	ErrNoDate    = errors.New("the file doesn't say when it was created")
	ErrCutOff    = errors.New("the file ends before </JMdict>")
)

// infoEntryID is the number of an entry that only describes the file.
const infoEntryID = 9999999

var (
	entityPattern = regexp.MustCompile(`<!ENTITY\s+(\S+)\s+"([^"]*)"\s*>`)
	datePattern   = regexp.MustCompile(`JMdict created:\s*(\d{4}-\d{2}-\d{2})`)
)

// Reader reads a JMdict file one entry at a time, so memory use doesn't grow
// with the file.
type Reader struct {
	xml    *xml.Decoder
	labels map[string]string
	date   time.Time
	// first is the tag of the first entry, which New has to read past to be sure
	// that it has seen the date.
	first *xml.StartElement
}

// New opens a JMdict file, packed with gzip or not, and reads up to its first
// entry.
//
// Every error of New and Next is ErrNotJMdict, ErrNoDate or ErrCutOff, so reading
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

// Date is the day that this version of the dictionary was made.
func (r *Reader) Date() time.Time { return r.date }

// readTop reads the definitions, the date and the root tag.
func (r *Reader) readTop() error {
	isJMdict := false
	for r.first == nil {
		token, err := r.xml.Token()
		if err != nil {
			if !isJMdict {
				return fmt.Errorf("%w: %w", ErrNotJMdict, err)
			}
			return contentError(err)
		}
		switch token := token.(type) {
		case xml.Directive:
			r.defineCodes(string(token))
		case xml.Comment:
			if err := r.readDate(string(token)); err != nil {
				return err
			}
		case xml.StartElement:
			switch {
			case !isJMdict && token.Name.Local == "JMdict":
				isJMdict = true
			case isJMdict && token.Name.Local == "entry":
				r.first = &token
			default:
				return fmt.Errorf("%w: unexpected <%s>", ErrNotJMdict, token.Name.Local)
			}
		case xml.EndElement:
			return fmt.Errorf("%w: it has no entries", ErrNotJMdict)
		}
	}
	if r.date.IsZero() {
		return ErrNoDate
	}
	return nil
}

// defineCodes reads the short codes that the file defines at its top, such as
// &vt;. Go's decoder doesn't load them, and refuses a code that it doesn't know.
// Each one stands for itself here, so the code can be told from its description.
func (r *Reader) defineCodes(doctype string) {
	r.xml.Entity = map[string]string{}
	r.labels = map[string]string{}
	for _, match := range entityPattern.FindAllStringSubmatch(doctype, -1) {
		code, description := match[1], match[2]
		r.xml.Entity[code] = code
		r.labels[code] = description
		if label, ok := plainLabel(code); ok {
			r.labels[code] = label
		}
	}
}

func (r *Reader) readDate(comment string) error {
	match := datePattern.FindStringSubmatch(comment)
	if match == nil {
		return nil
	}
	date, err := time.Parse(time.DateOnly, match[1])
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNoDate, err)
	}
	r.date = date
	return nil
}

// Next returns the next entry that can become a card, or io.EOF after the last
// one. It returns io.EOF only once the whole file proved to be complete.
func (r *Reader) Next() (*domain.Entry, error) {
	for {
		raw, err := r.nextRaw()
		if err != nil {
			return nil, err
		}
		entry := r.toDomain(raw)
		if raw.ID == infoEntryID || len(entry.Readings) == 0 || len(entry.Meanings) == 0 {
			continue
		}
		if entry.ID <= 0 {
			return nil, fmt.Errorf("%w: entry number %d", ErrNotJMdict, entry.ID)
		}
		return entry, nil
	}
}

func (r *Reader) nextRaw() (*rawEntry, error) {
	start := r.first
	r.first = nil
	for start == nil {
		token, err := r.xml.Token()
		if err != nil {
			return nil, contentError(err)
		}
		switch token := token.(type) {
		case xml.StartElement:
			if token.Name.Local != "entry" {
				return nil, fmt.Errorf("%w: unexpected <%s>", ErrNotJMdict, token.Name.Local)
			}
			start = &token
		case xml.EndElement:
			// </JMdict>: the decoder already checked that the tags match.
			return nil, r.readToEnd()
		}
	}
	raw := new(rawEntry)
	if err := r.xml.DecodeElement(raw, start); err != nil {
		return nil, fmt.Errorf("read entry after %d bytes: %w", r.xml.InputOffset(), contentError(err))
	}
	return raw, nil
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
	return fmt.Errorf("%w: %w", ErrNotJMdict, err)
}

type rawEntry struct {
	ID       int32        `xml:"ent_seq"`
	Writings []rawWriting `xml:"k_ele"`
	Readings []rawReading `xml:"r_ele"`
	Senses   []rawSense   `xml:"sense"`
}

type rawWriting struct {
	Text       string   `xml:"keb"`
	Info       []string `xml:"ke_inf"`
	Priorities []string `xml:"ke_pri"`
}

type rawReading struct {
	Text         string    `xml:"reb"`
	NoWriting    *struct{} `xml:"re_nokanji"`
	OnlyWritings []string  `xml:"re_restr"`
	Info         []string  `xml:"re_inf"`
	Priorities   []string  `xml:"re_pri"`
}

type rawSense struct {
	OnlyWritings []string `xml:"stagk"`
	OnlyReadings []string `xml:"stagr"`
	WordTypes    []string `xml:"pos"`
	Fields       []string `xml:"field"`
	Misc         []string `xml:"misc"`
	Info         []string `xml:"s_inf"`
	Dialects     []string `xml:"dial"`
	Glosses      []struct {
		Language string `xml:"lang,attr"`
		Text     string `xml:",chardata"`
	} `xml:"gloss"`
}

func (r *Reader) toDomain(raw *rawEntry) *domain.Entry {
	entry := &domain.Entry{ID: raw.ID}
	for _, writing := range raw.Writings {
		info := r.readInfo(writing.Info)
		entry.Writings = append(entry.Writings, domain.Writing{
			Text:       writing.Text,
			Common:     isCommon(writing.Priorities),
			Notes:      info.notes,
			SearchOnly: info.searchOnly,
			Demoted:    info.demoted,
		})
	}
	for _, reading := range raw.Readings {
		info := r.readInfo(reading.Info)
		entry.Readings = append(entry.Readings, domain.Reading{
			Text:         reading.Text,
			Common:       isCommon(reading.Priorities),
			Notes:        info.notes,
			SearchOnly:   info.searchOnly,
			Demoted:      info.demoted,
			NoWriting:    reading.NoWriting != nil,
			OnlyWritings: reading.OnlyWritings,
		})
	}

	var wordTypes []string
	for _, sense := range raw.Senses {
		// Before anything is left out: the next meaning can depend on this one.
		if len(sense.WordTypes) > 0 {
			wordTypes = r.toLabels(sense.WordTypes)
		}
		var glosses []string
		for _, gloss := range sense.Glosses {
			if text := strings.TrimSpace(gloss.Text); text != "" && (gloss.Language == "" || gloss.Language == "eng") {
				glosses = append(glosses, text)
			}
		}
		if len(glosses) == 0 {
			continue
		}
		entry.Meanings = append(entry.Meanings, domain.Meaning{
			WordTypes:   wordTypes,
			Notes:       slices.Concat(r.toLabels(sense.Misc), r.toLabels(sense.Fields), r.toLabels(sense.Dialects), sense.Info),
			UsuallyKana: slices.Contains(sense.Misc, "uk"),
			Glosses:     glosses,
			OnlyFor:     slices.Concat(sense.OnlyWritings, sense.OnlyReadings),
		})
	}
	return entry
}

type info struct {
	notes      []string
	searchOnly bool
	demoted    bool
}

// readInfo reads the codes that say what is unusual about a writing or reading.
func (r *Reader) readInfo(codes []string) info {
	var result info
	for _, code := range codes {
		switch code {
		case "sK", "sk":
			result.searchOnly = true
			continue
		case "rK", "oK", "iK", "rk", "ok", "ik":
			result.demoted = true
		}
		result.notes = append(result.notes, r.label(code))
	}
	return result
}

// isCommon follows JMdict's own rule for the words that it marks as common.
func isCommon(priorities []string) bool {
	return slices.ContainsFunc(priorities, func(priority string) bool {
		switch priority {
		case "news1", "ichi1", "spec1", "spec2", "gai1":
			return true
		}
		return false
	})
}

func (r *Reader) toLabels(codes []string) []string {
	labels := make([]string, len(codes))
	for i, code := range codes {
		labels[i] = r.label(code)
	}
	return labels
}

func (r *Reader) label(code string) string {
	if label, ok := r.labels[code]; ok {
		return label
	}
	return code
}

var _ ports.EntrySource = (*Reader)(nil)
