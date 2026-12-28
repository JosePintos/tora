package mapper

import (
	"strconv"
	"time"

	cardservices "github.com/JosePintos/tora/apps/api/internal/card/application/services"
	carddomain "github.com/JosePintos/tora/apps/api/internal/card/domain"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/model"
	"github.com/google/uuid"
)

// ToDictionaryWords turns what the dictionary found into what the card service
// needs to find the cards for it. The two contexts don't know each other.
func ToDictionaryWords(result *services.SearchResult) []cardservices.DictionaryWord {
	words := make([]cardservices.DictionaryWord, len(result.Words))
	for i, word := range result.Words {
		words[i] = cardservices.DictionaryWord{EntryID: word.Entry.ID, Fronts: word.Entry.UsualFronts()}
	}
	return words
}

// ToKanjiLiterals returns the kanji to ask the card service about.
func ToKanjiLiterals(result *services.SearchResult) []string {
	literals := make([]string, len(result.Kanji))
	for i, kanji := range result.Kanji {
		literals[i] = kanji.Literal
	}
	return literals
}

// ToGraphQLDictionarySearch takes the decks that have each word, by entry number,
// and what the user has for each kanji.
func ToGraphQLDictionarySearch(
	result *services.SearchResult,
	savedIn map[int32][]uuid.UUID,
	statuses map[string]carddomain.KanjiStatus,
) *model.DictionarySearch {
	search := &model.DictionarySearch{
		HasMore: result.HasMore,
		Entries: make([]*model.DictionaryEntry, len(result.Words)),
		Kanji:   make([]*model.DictionaryKanji, len(result.Kanji)),
	}
	if result.KanjiSourceDate != nil {
		date := result.KanjiSourceDate.Format(time.DateOnly)
		search.KanjiSourceDate = &date
	}
	for i, kanji := range result.Kanji {
		search.Kanji[i] = &model.DictionaryKanji{
			Literal:  kanji.Literal,
			Meanings: texts(kanji.FirstMeanings()),
			Status:   toGraphQLKanjiStatus(statuses[kanji.Literal]),
		}
	}
	if result.SourceDate != nil {
		date := result.SourceDate.Format(time.DateOnly)
		search.SourceDate = &date
	}
	for i, word := range result.Words {
		search.Entries[i] = toGraphQLDictionaryEntry(word, savedIn[word.Entry.ID])
	}
	return search
}

func toGraphQLKanjiStatus(status carddomain.KanjiStatus) model.KanjiStatus {
	switch status {
	case carddomain.KanjiHasCard:
		return model.KanjiStatusHasCard
	case carddomain.KanjiKnown:
		return model.KanjiStatusKnown
	default:
		return model.KanjiStatusNew
	}
}

func toGraphQLDictionaryEntry(word services.Word, deckIDs []uuid.UUID) *model.DictionaryEntry {
	entry := &model.DictionaryEntry{
		ID:       strconv.FormatInt(int64(word.Entry.ID), 10),
		Forms:    make([]*model.DictionaryForm, len(word.Forms)),
		Meanings: make([]*model.DictionaryMeaning, len(word.Entry.Meanings)),
		// Never nil: the schema doesn't allow null.
		SavedInDeckIds: make([]string, len(deckIDs)),
	}
	for i, id := range deckIDs {
		entry.SavedInDeckIds[i] = id.String()
	}
	for i, form := range word.Forms {
		entry.Forms[i] = toGraphQLDictionaryForm(form)
	}
	for i, meaning := range word.Entry.Meanings {
		entry.Meanings[i] = &model.DictionaryMeaning{
			WordTypes: texts(meaning.WordTypes),
			Notes:     texts(meaning.Notes),
			Glosses:   texts(meaning.Glosses),
			OnlyFor:   texts(meaning.OnlyFor),
		}
	}
	return entry
}

func toGraphQLDictionaryForm(form services.Form) *model.DictionaryForm {
	var reading *string
	if form.Reading != "" {
		reading = &form.Reading
	}
	// Nil stays nil, which is null: the word can't be split.
	var parts []*model.KanjiPart
	if form.Parts != nil {
		parts = make([]*model.KanjiPart, len(form.Parts))
		for i, part := range form.Parts {
			parts[i] = &model.KanjiPart{Kanji: part.Kanji, Reading: part.Reading}
		}
	}
	return &model.DictionaryForm{
		Front:   form.Front,
		Reading: reading,
		Common:  form.Common,
		Notes:   texts(form.Notes),
		Parts:   parts,
	}
}

// texts turns nil into an empty list. The schema doesn't allow null there, and
// gqlgen reports a nil slice as one.
func texts(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}
