/* eslint-disable */
import type { DocumentTypeDecoration } from '@graphql-typed-document-node/core';
/** Internal type. DO NOT USE DIRECTLY. */
type Exact<T extends { [key: string]: unknown }> = { [K in keyof T]: T[K] };
/** Internal type. DO NOT USE DIRECTLY. */
export type Incremental<T> = T | { [P in keyof T]?: P extends ' $fragmentName' | '__typename' ? T[P] : never };
export type AnswerCardInput = {
  cardId: string;
  rating: Rating;
};

export type CardKanjiInput = {
  /** Left out or null: nothing changes for this kanji. Only its readings are stored. */
  choice?: KanjiChoice | null | undefined;
  /** One kanji of the front, and each one once. Never the repeat mark 々, which counts as the kanji before it. */
  kanji: string;
  /** The back of the kanji card. Required with LEARN, ignored otherwise. */
  meaning?: string | null | undefined;
  /** One for each time the kanji is in the front, in order. An empty text: no reading. */
  readings: Array<string>;
};

/** Where a card is in its learning lifecycle. */
export type CardState =
  | 'LEARNING'
  | 'NEW'
  | 'RELEARNING'
  | 'REVIEW';

export type CreateCardInput = {
  back: string;
  deckId: string;
  /**
   * The number of the dictionary entry the card is made from, as searchDictionary returns it.
   * Left out or null: the card was typed by hand. An entry that doesn't exist is a
   * BAD_USER_INPUT error.
   */
  dictionaryEntryId?: string | null | undefined;
  front: string;
  /**
   * What to do with the kanji of the front, at most 20. It needs a dictionaryEntryId.
   * The cards for the kanji to learn go in the same deck, and Study offers them before
   * this card. Everything is saved, or nothing is. A kanji that already has a card gets
   * no second one, and that is no error.
   */
  kanji?: Array<CardKanjiInput> | null | undefined;
  /**
   * How the front is read: kana, with spaces and punctuation if you need them.
   * Left out, null, empty or only spaces: the card has no reading.
   */
  reading?: string | null | undefined;
  /**
   * A UUID you make up for this card, so that sending it again after a lost reply is safe.
   * If a card in this deck was already created with it, createCard adds nothing: it returns
   * that card as it is now, and ignores the text you sent.
   * Without it, every call adds a card.
   */
  requestId?: string | null | undefined;
  /**
   * The sentence where the learner met the word: any text, at most 1000 characters.
   * Left out, null, empty or only spaces: the card has no sentence. The kanji cards that
   * the word brings in never get it.
   */
  sentence?: string | null | undefined;
};

export type CreateDeckInput = {
  name: string;
};

export type KanjiChoice =
  /** The user knows the kanji already, so it gets no card and isn't offered again. */
  | 'KNOWN'
  /** Add a card for the kanji. Refused when the front is only that kanji. */
  | 'LEARN';

/** Where the user is with a kanji. */
export type KanjiProgress =
  /** Their kanji card is in the REVIEW state, or they said that they know the kanji. */
  | 'LEARNED'
  /** They have a kanji card that isn't in the REVIEW state. */
  | 'LEARNING'
  /** They have no kanji card, and never said that they know it. */
  | 'NO_CARD';

/** What the authenticated user has for a kanji. */
export type KanjiStatus =
  | 'HAS_CARD'
  /** The user said that they know it. It has no card. */
  | 'KNOWN'
  | 'NEW';

export type LoginInput = {
  password: string;
  username: string;
};

/** How well the user recalled a card. */
export type Rating =
  /** Forgotten. The card goes back to short (re)learning steps. */
  | 'AGAIN'
  /** Recalled immediately. */
  | 'EASY'
  /** Recalled after some thought. */
  | 'GOOD'
  /** Recalled, with serious difficulty. */
  | 'HARD';

export type RegisterInput = {
  password: string;
  username: string;
};

export type RenameDeckInput = {
  deckId: string;
  name: string;
};

export type SaveKanjiStoryInput = {
  /** The card whose page you write on. The story is for all your cards with this kanji. */
  cardId: string;
  kanji: string;
  /** A reading as cardStories returns it. Left out or null: the story is about the meaning. */
  reading?: string | null | undefined;
  /** At most 1,000 characters. Empty, or only spaces: the story is removed. */
  story: string;
};

export type SaveWordStoryInput = {
  cardId: string;
  /** At most 1,000 characters. Empty, or only spaces: the story is removed. */
  story: string;
};

export type UpdateCardInput = {
  back: string;
  cardId: string;
  front: string;
  /**
   * How the front is read: kana, with spaces and punctuation if you need them.
   * Left out or null keeps the stored reading, so null does not remove it.
   * An empty text, or only spaces, removes it.
   */
  reading?: string | null | undefined;
  /**
   * The sentence where the learner met the word: any text, at most 1000 characters.
   * Left out or null keeps the stored sentence, so null does not remove it.
   * An empty text, or only spaces, removes it. A kanji card can't have one: any other text
   * is a BAD_USER_INPUT error.
   */
  sentence?: string | null | undefined;
};

export type CardsQueryVariables = Exact<{
  deckId: string;
}>;


export type CardsQuery = { cards: Array<{ id: string, front: string, back: string, reading: string | null, sentence: string | null, inWord: string | null }> };

export type CreateCardMutationVariables = Exact<{
  input: CreateCardInput;
}>;


export type CreateCardMutation = { createCard: { id: string, front: string, back: string, reading: string | null, sentence: string | null, inWord: string | null } };

export type UpdateCardMutationVariables = Exact<{
  input: UpdateCardInput;
}>;


export type UpdateCardMutation = { updateCard: { id: string, front: string, back: string, reading: string | null, sentence: string | null, inWord: string | null } };

export type DeleteCardMutationVariables = Exact<{
  cardId: string;
}>;


export type DeleteCardMutation = { deleteCard: string };

export type DecksQueryVariables = Exact<{ [key: string]: never; }>;


export type DecksQuery = { decks: Array<{ id: string, name: string, cardCount: number }> };

export type CreateDeckMutationVariables = Exact<{
  input: CreateDeckInput;
}>;


export type CreateDeckMutation = { createDeck: { id: string, name: string, cardCount: number } };

export type RenameDeckMutationVariables = Exact<{
  input: RenameDeckInput;
}>;


export type RenameDeckMutation = { renameDeck: { id: string, name: string, cardCount: number } };

export type SearchDictionaryQueryVariables = Exact<{
  text: string;
}>;


export type SearchDictionaryQuery = { searchDictionary: { sourceDate: string | null, hasMore: boolean, kanjiSourceDate: string | null, kanji: Array<{ literal: string, meanings: Array<string>, status: KanjiStatus }>, entries: Array<{ id: string, savedInDeckIds: Array<string>, forms: Array<{ front: string, reading: string | null, common: boolean, notes: Array<string>, parts: Array<{ kanji: string, reading: string }> | null }>, meanings: Array<{ wordTypes: Array<string>, notes: Array<string>, glosses: Array<string>, onlyFor: Array<string> }> }> } };

export type KanjiPageQueryVariables = Exact<{
  kanji: string;
}>;


export type KanjiPageQuery = { kanjiPage: { meanings: Array<string>, onReadings: Array<string>, kunReadings: Array<string>, kanjiSourceDate: string | null, progress: KanjiProgress, kanjiCardId: string | null, meaningStory: string | null, hasMore: boolean, readings: Array<{ reading: string, story: string | null, words: Array<{ cardId: string, front: string, reading: string | null, back: string, sounds: Array<string> }> }>, otherWords: Array<{ cardId: string, front: string, reading: string | null, back: string, sounds: Array<string> }> } };

export type MyKanjiQueryVariables = Exact<{ [key: string]: never; }>;


export type MyKanjiQuery = { myKanji: { kanjiSourceDate: string | null, kanji: Array<{ kanji: string, meaning: string | null, wordCount: number, progress: KanjiProgress }> } };

export type CardStoriesQueryVariables = Exact<{
  cardId: string;
}>;


export type CardStoriesQuery = { cardStories: { wordStory: string | null, kanjiSourceDate: string | null, card: { id: string, deckId: string, front: string, back: string, reading: string | null, inWord: string | null }, kanji: Array<{ kanji: string, meanings: Array<string>, meaningStory: string | null, readings: Array<{ reading: string, sounds: Array<string>, story: string | null }> }> } };

export type StudyStoriesQueryVariables = Exact<{
  cardId: string;
}>;


export type StudyStoriesQuery = { cardStories: { wordStory: string | null, kanji: Array<{ kanji: string, learned: boolean, meaningStory: string | null, readings: Array<{ reading: string, sounds: Array<string>, story: string | null }> }> } };

export type SaveWordStoryMutationVariables = Exact<{
  input: SaveWordStoryInput;
}>;


export type SaveWordStoryMutation = { saveWordStory: string | null };

export type SaveKanjiStoryMutationVariables = Exact<{
  input: SaveKanjiStoryInput;
}>;


export type SaveKanjiStoryMutation = { saveKanjiStory: string | null };

export type StudyStatsQueryVariables = Exact<{ [key: string]: never; }>;


export type StudyStatsQuery = { studyStats: { dueNow: number, newLeftToday: number, reviewedToday: number, nextDueInSeconds: number | null, newCardsResetInSeconds: number, cardsByState: { new: number, learning: number, review: number, relearning: number } } };

export type StudyQueueQueryVariables = Exact<{
  first: number;
}>;


export type StudyQueueQuery = { dueCards: { edges: Array<{ node: { card: { id: string, front: string, back: string, reading: string | null, sentence: string | null, inWord: string | null }, schedule: { state: CardState } } }>, pageInfo: { hasNextPage: boolean } }, newCards: { edges: Array<{ node: { card: { id: string, front: string, back: string, reading: string | null, sentence: string | null, inWord: string | null }, schedule: { state: CardState } } }> } };

export type StudyFragment = { card: { id: string, front: string, back: string, reading: string | null, sentence: string | null, inWord: string | null }, schedule: { state: CardState } };

export type AnswerCardMutationVariables = Exact<{
  input: AnswerCardInput;
}>;


export type AnswerCardMutation = { answerCard: { cardId: string, state: CardState, due: string, lastReview: string | null } };

export type RegisterMutationVariables = Exact<{
  input: RegisterInput;
}>;


export type RegisterMutation = { register: { id: string } };

export type LoginMutationVariables = Exact<{
  input: LoginInput;
}>;


export type LoginMutation = { login: { token: string } };

export class TypedDocumentString<TResult, TVariables>
  extends String
  implements DocumentTypeDecoration<TResult, TVariables>
{
  __apiType?: NonNullable<DocumentTypeDecoration<TResult, TVariables>['__apiType']>;
  private value: string;
  public __meta__?: Record<string, any> | undefined;

  constructor(value: string, __meta__?: Record<string, any> | undefined) {
    super(value);
    this.value = value;
    this.__meta__ = __meta__;
  }

  override toString(): string & DocumentTypeDecoration<TResult, TVariables> {
    return this.value;
  }
}
export const StudyFragmentDoc = new TypedDocumentString(`
    fragment Study on ScheduledCard {
  card {
    id
    front
    back
    reading
    sentence
    inWord
  }
  schedule {
    state
  }
}
    `, {"fragmentName":"Study"}) as unknown as TypedDocumentString<StudyFragment, unknown>;
export const CardsDocument = new TypedDocumentString(`
    query Cards($deckId: ID!) {
  cards(deckId: $deckId) {
    id
    front
    back
    reading
    sentence
    inWord
  }
}
    `) as unknown as TypedDocumentString<CardsQuery, CardsQueryVariables>;
export const CreateCardDocument = new TypedDocumentString(`
    mutation CreateCard($input: CreateCardInput!) {
  createCard(input: $input) {
    id
    front
    back
    reading
    sentence
    inWord
  }
}
    `) as unknown as TypedDocumentString<CreateCardMutation, CreateCardMutationVariables>;
export const UpdateCardDocument = new TypedDocumentString(`
    mutation UpdateCard($input: UpdateCardInput!) {
  updateCard(input: $input) {
    id
    front
    back
    reading
    sentence
    inWord
  }
}
    `) as unknown as TypedDocumentString<UpdateCardMutation, UpdateCardMutationVariables>;
export const DeleteCardDocument = new TypedDocumentString(`
    mutation DeleteCard($cardId: ID!) {
  deleteCard(cardId: $cardId)
}
    `) as unknown as TypedDocumentString<DeleteCardMutation, DeleteCardMutationVariables>;
export const DecksDocument = new TypedDocumentString(`
    query Decks {
  decks {
    id
    name
    cardCount
  }
}
    `) as unknown as TypedDocumentString<DecksQuery, DecksQueryVariables>;
export const CreateDeckDocument = new TypedDocumentString(`
    mutation CreateDeck($input: CreateDeckInput!) {
  createDeck(input: $input) {
    id
    name
    cardCount
  }
}
    `) as unknown as TypedDocumentString<CreateDeckMutation, CreateDeckMutationVariables>;
export const RenameDeckDocument = new TypedDocumentString(`
    mutation RenameDeck($input: RenameDeckInput!) {
  renameDeck(input: $input) {
    id
    name
    cardCount
  }
}
    `) as unknown as TypedDocumentString<RenameDeckMutation, RenameDeckMutationVariables>;
export const SearchDictionaryDocument = new TypedDocumentString(`
    query SearchDictionary($text: String!) {
  searchDictionary(text: $text) {
    sourceDate
    hasMore
    kanjiSourceDate
    kanji {
      literal
      meanings
      status
    }
    entries {
      id
      forms {
        front
        reading
        common
        notes
        parts {
          kanji
          reading
        }
      }
      meanings {
        wordTypes
        notes
        glosses
        onlyFor
      }
      savedInDeckIds
    }
  }
}
    `) as unknown as TypedDocumentString<SearchDictionaryQuery, SearchDictionaryQueryVariables>;
export const KanjiPageDocument = new TypedDocumentString(`
    query KanjiPage($kanji: String!) {
  kanjiPage(kanji: $kanji) {
    meanings
    onReadings
    kunReadings
    kanjiSourceDate
    progress
    kanjiCardId
    meaningStory
    readings {
      reading
      story
      words {
        cardId
        front
        reading
        back
        sounds
      }
    }
    otherWords {
      cardId
      front
      reading
      back
      sounds
    }
    hasMore
  }
}
    `) as unknown as TypedDocumentString<KanjiPageQuery, KanjiPageQueryVariables>;
export const MyKanjiDocument = new TypedDocumentString(`
    query MyKanji {
  myKanji {
    kanjiSourceDate
    kanji {
      kanji
      meaning
      wordCount
      progress
    }
  }
}
    `) as unknown as TypedDocumentString<MyKanjiQuery, MyKanjiQueryVariables>;
export const CardStoriesDocument = new TypedDocumentString(`
    query CardStories($cardId: ID!) {
  cardStories(cardId: $cardId) {
    card {
      id
      deckId
      front
      back
      reading
      inWord
    }
    wordStory
    kanji {
      kanji
      meanings
      meaningStory
      readings {
        reading
        sounds
        story
      }
    }
    kanjiSourceDate
  }
}
    `) as unknown as TypedDocumentString<CardStoriesQuery, CardStoriesQueryVariables>;
export const StudyStoriesDocument = new TypedDocumentString(`
    query StudyStories($cardId: ID!) {
  cardStories(cardId: $cardId) {
    wordStory
    kanji {
      kanji
      learned
      meaningStory
      readings {
        reading
        sounds
        story
      }
    }
  }
}
    `) as unknown as TypedDocumentString<StudyStoriesQuery, StudyStoriesQueryVariables>;
export const SaveWordStoryDocument = new TypedDocumentString(`
    mutation SaveWordStory($input: SaveWordStoryInput!) {
  saveWordStory(input: $input)
}
    `) as unknown as TypedDocumentString<SaveWordStoryMutation, SaveWordStoryMutationVariables>;
export const SaveKanjiStoryDocument = new TypedDocumentString(`
    mutation SaveKanjiStory($input: SaveKanjiStoryInput!) {
  saveKanjiStory(input: $input)
}
    `) as unknown as TypedDocumentString<SaveKanjiStoryMutation, SaveKanjiStoryMutationVariables>;
export const StudyStatsDocument = new TypedDocumentString(`
    query StudyStats {
  studyStats {
    dueNow
    newLeftToday
    reviewedToday
    cardsByState {
      new
      learning
      review
      relearning
    }
    nextDueInSeconds
    newCardsResetInSeconds
  }
}
    `) as unknown as TypedDocumentString<StudyStatsQuery, StudyStatsQueryVariables>;
export const StudyQueueDocument = new TypedDocumentString(`
    query StudyQueue($first: Int!) {
  dueCards(first: $first) {
    edges {
      node {
        ...Study
      }
    }
    pageInfo {
      hasNextPage
    }
  }
  newCards(first: $first) {
    edges {
      node {
        ...Study
      }
    }
  }
}
    fragment Study on ScheduledCard {
  card {
    id
    front
    back
    reading
    sentence
    inWord
  }
  schedule {
    state
  }
}`) as unknown as TypedDocumentString<StudyQueueQuery, StudyQueueQueryVariables>;
export const AnswerCardDocument = new TypedDocumentString(`
    mutation AnswerCard($input: AnswerCardInput!) {
  answerCard(input: $input) {
    cardId
    state
    due
    lastReview
  }
}
    `) as unknown as TypedDocumentString<AnswerCardMutation, AnswerCardMutationVariables>;
export const RegisterDocument = new TypedDocumentString(`
    mutation Register($input: RegisterInput!) {
  register(input: $input) {
    id
  }
}
    `) as unknown as TypedDocumentString<RegisterMutation, RegisterMutationVariables>;
export const LoginDocument = new TypedDocumentString(`
    mutation Login($input: LoginInput!) {
  login(input: $input) {
    token
  }
}
    `) as unknown as TypedDocumentString<LoginMutation, LoginMutationVariables>;