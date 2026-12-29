package domain

import "github.com/google/uuid"

// OwnedKanji is a kanji that the learner has a card for, or said that they know.
type OwnedKanji struct {
	// CardID is the kanji card. Nil means "I know it".
	CardID *uuid.UUID
}

// isLearned is the rule for when the stories of a kanji step aside. A card that is
// due stays in Review until it is answered, so it still counts. One that was
// forgotten is relearned first, so it doesn't.
func (k OwnedKanji) isLearned(inReview map[uuid.UUID]bool) bool {
	return k.CardID == nil || inReview[*k.CardID]
}
