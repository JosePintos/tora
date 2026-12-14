package resolvers

import (
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/mapper"
	"github.com/JosePintos/tora/apps/api/internal/review/application/ports"
)

// DefaultPageSize is used when a client passes `first: null` explicitly. The
// schema's default (`first: Int = 20`) covers an omitted argument.
const DefaultPageSize = 20

// pageArgs converts Relay-style `first` and `after` arguments. The service
// validates the page size; this only decodes the cursor.
func pageArgs(first *int32, after *string) (int, *ports.Position, error) {
	size := DefaultPageSize
	if first != nil {
		size = int(*first)
	}
	if after == nil {
		return size, nil, nil
	}
	due, cardID, err := mapper.DecodeCursor(*after)
	if err != nil {
		return 0, nil, err
	}
	return size, &ports.Position{Due: due, CardID: cardID}, nil
}
