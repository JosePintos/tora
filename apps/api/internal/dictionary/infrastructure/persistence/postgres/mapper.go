package postgres

import (
	"encoding/json"
	"fmt"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"github.com/JosePintos/tora/apps/api/internal/platform/database/sqlc"
)

// The shape of dictionary_entries.content. Only this file writes and reads it,
// and Postgres can't check it: a renamed field here needs a new load.
type content struct {
	Writings []writing `json:"writings"`
	Readings []reading `json:"readings"`
	Meanings []meaning `json:"meanings"`
}

type writing struct {
	Text       string   `json:"text"`
	Common     bool     `json:"common"`
	Notes      []string `json:"notes"`
	SearchOnly bool     `json:"searchOnly"`
	Demoted    bool     `json:"demoted"`
}

type reading struct {
	Text         string   `json:"text"`
	Common       bool     `json:"common"`
	Notes        []string `json:"notes"`
	SearchOnly   bool     `json:"searchOnly"`
	Demoted      bool     `json:"demoted"`
	NoWriting    bool     `json:"noWriting"`
	OnlyWritings []string `json:"onlyWritings"`
}

type meaning struct {
	WordTypes   []string `json:"wordTypes"`
	Notes       []string `json:"notes"`
	UsuallyKana bool     `json:"usuallyKana"`
	Glosses     []string `json:"glosses"`
	OnlyFor     []string `json:"onlyFor"`
}

func toDB(entry *domain.Entry) (sqlc.CopyDictionaryEntriesParams, error) {
	stored := content{
		Writings: make([]writing, len(entry.Writings)),
		Readings: make([]reading, len(entry.Readings)),
		Meanings: make([]meaning, len(entry.Meanings)),
	}
	for i, w := range entry.Writings {
		stored.Writings[i] = writing{
			Text:       w.Text,
			Common:     w.Common,
			Notes:      list(w.Notes),
			SearchOnly: w.SearchOnly,
			Demoted:    w.Demoted,
		}
	}
	for i, r := range entry.Readings {
		stored.Readings[i] = reading{
			Text:         r.Text,
			Common:       r.Common,
			Notes:        list(r.Notes),
			SearchOnly:   r.SearchOnly,
			Demoted:      r.Demoted,
			NoWriting:    r.NoWriting,
			OnlyWritings: list(r.OnlyWritings),
		}
	}
	for i, m := range entry.Meanings {
		stored.Meanings[i] = meaning{
			WordTypes:   list(m.WordTypes),
			Notes:       list(m.Notes),
			UsuallyKana: m.UsuallyKana,
			Glosses:     list(m.Glosses),
			OnlyFor:     list(m.OnlyFor),
		}
	}
	encoded, err := json.Marshal(stored)
	if err != nil {
		return sqlc.CopyDictionaryEntriesParams{}, fmt.Errorf("encode dictionary entry %d: %w", entry.ID, err)
	}
	return sqlc.CopyDictionaryEntriesParams{ID: entry.ID, Content: encoded}, nil
}

func toDomain(row sqlc.DictionaryEntry) (*domain.Entry, error) {
	var stored content
	if err := json.Unmarshal(row.Content, &stored); err != nil {
		return nil, fmt.Errorf("decode dictionary entry %d: %w", row.ID, err)
	}
	entry := &domain.Entry{
		ID:       row.ID,
		Writings: make([]domain.Writing, len(stored.Writings)),
		Readings: make([]domain.Reading, len(stored.Readings)),
		Meanings: make([]domain.Meaning, len(stored.Meanings)),
	}
	for i, w := range stored.Writings {
		entry.Writings[i] = domain.Writing{
			Text:       w.Text,
			Common:     w.Common,
			Notes:      w.Notes,
			SearchOnly: w.SearchOnly,
			Demoted:    w.Demoted,
		}
	}
	for i, r := range stored.Readings {
		entry.Readings[i] = domain.Reading{
			Text:         r.Text,
			Common:       r.Common,
			Notes:        r.Notes,
			SearchOnly:   r.SearchOnly,
			Demoted:      r.Demoted,
			NoWriting:    r.NoWriting,
			OnlyWritings: r.OnlyWritings,
		}
	}
	for i, m := range stored.Meanings {
		entry.Meanings[i] = domain.Meaning{
			WordTypes:   m.WordTypes,
			Notes:       m.Notes,
			UsuallyKana: m.UsuallyKana,
			Glosses:     m.Glosses,
			OnlyFor:     m.OnlyFor,
		}
	}
	return entry, nil
}

// list stores an empty list as [] and not as null.
func list(texts []string) []string {
	if texts == nil {
		return []string{}
	}
	return texts
}
