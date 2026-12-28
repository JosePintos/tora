package dictionaryaccess

import (
	"context"
	"errors"
	"testing"

	"github.com/JosePintos/tora/apps/api/internal/card/application/ports"
)

type mockEntries struct {
	EntryExistsFn    func(ctx context.Context, id int32) (bool, error)
	MissingEntriesFn func(ctx context.Context, ids []int32) ([]int32, error)
}

func (m *mockEntries) EntryExists(ctx context.Context, id int32) (bool, error) {
	return m.EntryExistsFn(ctx, id)
}

func (m *mockEntries) MissingEntries(ctx context.Context, ids []int32) ([]int32, error) {
	return m.MissingEntriesFn(ctx, ids)
}

// covers: spec 0008 AC-15
func TestEnsureEntryExists(t *testing.T) {
	const entryID = int32(1373970)
	errDatabase := errors.New("connection refused")

	for _, tt := range []struct {
		name    string
		exists  bool
		err     error
		wantErr error
	}{
		{"an entry in the dictionary", true, nil, nil},
		{"a missing entry becomes the card context's error", false, nil, ports.ErrEntryNotFound},
		// Otherwise a database failure would tell the learner to remove the link.
		{"a failure isn't a missing entry", false, errDatabase, errDatabase},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entries := &mockEntries{EntryExistsFn: func(_ context.Context, id int32) (bool, error) {
				if id != entryID {
					t.Errorf("asked for entry %d, want %d", id, entryID)
				}
				return tt.exists, tt.err
			}}

			err := New(entries).EnsureEntryExists(context.Background(), entryID)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("EnsureEntryExists() = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
