// Package dictionaryaccess implements the card context's DictionaryAccess port by
// asking the dictionary context. It is the only place where the card context
// touches dictionary code.
package dictionaryaccess

import (
	"context"

	"github.com/JosePintos/tora/apps/api/internal/card/application/ports"
)

// Entries is the part of the dictionary service this adapter uses.
type Entries interface {
	EntryExists(ctx context.Context, id int32) (bool, error)
}

type Adapter struct {
	entries Entries
}

func New(entries Entries) *Adapter {
	return &Adapter{entries: entries}
}

func (a *Adapter) EnsureEntryExists(ctx context.Context, id int32) error {
	exists, err := a.entries.EntryExists(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return ports.ErrEntryNotFound
	}
	return nil
}

var _ ports.DictionaryAccess = (*Adapter)(nil)
