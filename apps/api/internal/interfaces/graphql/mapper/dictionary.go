package mapper

import (
	"strconv"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"github.com/JosePintos/tora/apps/api/internal/interfaces/graphql/model"
)

func ToGraphQLDictionarySearch(result *services.SearchResult) *model.DictionarySearch {
	search := &model.DictionarySearch{
		HasMore: result.HasMore,
		Entries: make([]*model.DictionaryEntry, len(result.Words)),
	}
	if result.SourceDate != nil {
		date := result.SourceDate.Format(time.DateOnly)
		search.SourceDate = &date
	}
	for i, word := range result.Words {
		search.Entries[i] = toGraphQLDictionaryEntry(word)
	}
	return search
}

func toGraphQLDictionaryEntry(word services.Word) *model.DictionaryEntry {
	entry := &model.DictionaryEntry{
		ID:       strconv.FormatInt(int64(word.Entry.ID), 10),
		Forms:    make([]*model.DictionaryForm, len(word.Forms)),
		Meanings: make([]*model.DictionaryMeaning, len(word.Entry.Meanings)),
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

func toGraphQLDictionaryForm(form domain.Form) *model.DictionaryForm {
	var reading *string
	if form.Reading != "" {
		reading = &form.Reading
	}
	return &model.DictionaryForm{
		Front:   form.Front,
		Reading: reading,
		Common:  form.Common,
		Notes:   texts(form.Notes),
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
