/* eslint-disable */
import * as types from './graphql';



/**
 * Map of all GraphQL operations in the project.
 *
 * This map has several performance disadvantages:
 * 1. It is not tree-shakeable, so it will include all operations in the project.
 * 2. It is not minifiable, so the string of a GraphQL query will be multiple times inside the bundle.
 * 3. It does not support dead code elimination, so it will add unused operations.
 *
 * Therefore it is highly recommended to use the babel or swc plugin for production.
 * Learn more about it here: https://the-guild.dev/graphql/codegen/plugins/presets/preset-client#reducing-bundle-size
 */
type Documents = {
    "\n  query Cards($deckId: ID!) {\n    cards(deckId: $deckId) { id front back reading sentence inWord }\n  }\n": typeof types.CardsDocument,
    "\n  mutation CreateCard($input: CreateCardInput!) {\n    createCard(input: $input) { id front back reading sentence inWord }\n  }\n": typeof types.CreateCardDocument,
    "\n  mutation UpdateCard($input: UpdateCardInput!) {\n    updateCard(input: $input) { id front back reading sentence inWord }\n  }\n": typeof types.UpdateCardDocument,
    "\n  mutation DeleteCard($cardId: ID!) {\n    deleteCard(cardId: $cardId)\n  }\n": typeof types.DeleteCardDocument,
    "\n  query Decks {\n    decks { id name cardCount }\n  }\n": typeof types.DecksDocument,
    "\n  mutation CreateDeck($input: CreateDeckInput!) {\n    createDeck(input: $input) { id name cardCount }\n  }\n": typeof types.CreateDeckDocument,
    "\n  mutation RenameDeck($input: RenameDeckInput!) {\n    renameDeck(input: $input) { id name cardCount }\n  }\n": typeof types.RenameDeckDocument,
    "\n  query SearchDictionary($text: String!) {\n    searchDictionary(text: $text) {\n      sourceDate\n      hasMore\n      kanjiSourceDate\n      kanji { literal meanings status }\n      entries {\n        id\n        forms { front reading common notes parts { kanji reading } }\n        meanings { wordTypes notes glosses onlyFor }\n        savedInDeckIds\n      }\n    }\n  }\n": typeof types.SearchDictionaryDocument,
    "\n  query KanjiPage($kanji: String!) {\n    kanjiPage(kanji: $kanji) {\n      meanings\n      onReadings\n      kunReadings\n      kanjiSourceDate\n      progress\n      kanjiCardId\n      meaningStory\n      readings {\n        reading\n        story\n        words { cardId front reading back sounds }\n      }\n      otherWords { cardId front reading back sounds }\n      hasMore\n    }\n  }\n": typeof types.KanjiPageDocument,
    "\n  query MyKanji {\n    myKanji {\n      kanjiSourceDate\n      kanji { kanji meaning wordCount progress }\n    }\n  }\n": typeof types.MyKanjiDocument,
    "\n  query CardStories($cardId: ID!) {\n    cardStories(cardId: $cardId) {\n      card { id deckId front back reading inWord }\n      wordStory\n      kanji {\n        kanji\n        meanings\n        meaningStory\n        readings { reading sounds story }\n      }\n      kanjiSourceDate\n    }\n  }\n": typeof types.CardStoriesDocument,
    "\n  query StudyStories($cardId: ID!) {\n    cardStories(cardId: $cardId) {\n      wordStory\n      kanji {\n        kanji\n        learned\n        meaningStory\n        readings { reading sounds story }\n      }\n    }\n  }\n": typeof types.StudyStoriesDocument,
    "\n  mutation SaveWordStory($input: SaveWordStoryInput!) {\n    saveWordStory(input: $input)\n  }\n": typeof types.SaveWordStoryDocument,
    "\n  mutation SaveKanjiStory($input: SaveKanjiStoryInput!) {\n    saveKanjiStory(input: $input)\n  }\n": typeof types.SaveKanjiStoryDocument,
    "\n  query StudyStats {\n    studyStats {\n      dueNow\n      newLeftToday\n      reviewedToday\n      cardsByState { new learning review relearning }\n      nextDueInSeconds\n      newCardsResetInSeconds\n    }\n  }\n": typeof types.StudyStatsDocument,
    "\n  query StudyQueue($first: Int!) {\n    dueCards(first: $first) { edges { node { ...Study } } pageInfo { hasNextPage } }\n    newCards(first: $first) { edges { node { ...Study } } }\n  }\n  fragment Study on ScheduledCard {\n    card { id front back reading sentence inWord }\n    schedule { state }\n  }\n": typeof types.StudyQueueDocument,
    "\n  mutation AnswerCard($input: AnswerCardInput!) {\n    answerCard(input: $input) { cardId state due lastReview }\n  }\n": typeof types.AnswerCardDocument,
    "\n  mutation Register($input: RegisterInput!) {\n    register(input: $input) { id }\n  }\n": typeof types.RegisterDocument,
    "\n  mutation Login($input: LoginInput!) {\n    login(input: $input) { token }\n  }\n": typeof types.LoginDocument,
};
const documents: Documents = {
    "\n  query Cards($deckId: ID!) {\n    cards(deckId: $deckId) { id front back reading sentence inWord }\n  }\n": types.CardsDocument,
    "\n  mutation CreateCard($input: CreateCardInput!) {\n    createCard(input: $input) { id front back reading sentence inWord }\n  }\n": types.CreateCardDocument,
    "\n  mutation UpdateCard($input: UpdateCardInput!) {\n    updateCard(input: $input) { id front back reading sentence inWord }\n  }\n": types.UpdateCardDocument,
    "\n  mutation DeleteCard($cardId: ID!) {\n    deleteCard(cardId: $cardId)\n  }\n": types.DeleteCardDocument,
    "\n  query Decks {\n    decks { id name cardCount }\n  }\n": types.DecksDocument,
    "\n  mutation CreateDeck($input: CreateDeckInput!) {\n    createDeck(input: $input) { id name cardCount }\n  }\n": types.CreateDeckDocument,
    "\n  mutation RenameDeck($input: RenameDeckInput!) {\n    renameDeck(input: $input) { id name cardCount }\n  }\n": types.RenameDeckDocument,
    "\n  query SearchDictionary($text: String!) {\n    searchDictionary(text: $text) {\n      sourceDate\n      hasMore\n      kanjiSourceDate\n      kanji { literal meanings status }\n      entries {\n        id\n        forms { front reading common notes parts { kanji reading } }\n        meanings { wordTypes notes glosses onlyFor }\n        savedInDeckIds\n      }\n    }\n  }\n": types.SearchDictionaryDocument,
    "\n  query KanjiPage($kanji: String!) {\n    kanjiPage(kanji: $kanji) {\n      meanings\n      onReadings\n      kunReadings\n      kanjiSourceDate\n      progress\n      kanjiCardId\n      meaningStory\n      readings {\n        reading\n        story\n        words { cardId front reading back sounds }\n      }\n      otherWords { cardId front reading back sounds }\n      hasMore\n    }\n  }\n": types.KanjiPageDocument,
    "\n  query MyKanji {\n    myKanji {\n      kanjiSourceDate\n      kanji { kanji meaning wordCount progress }\n    }\n  }\n": types.MyKanjiDocument,
    "\n  query CardStories($cardId: ID!) {\n    cardStories(cardId: $cardId) {\n      card { id deckId front back reading inWord }\n      wordStory\n      kanji {\n        kanji\n        meanings\n        meaningStory\n        readings { reading sounds story }\n      }\n      kanjiSourceDate\n    }\n  }\n": types.CardStoriesDocument,
    "\n  query StudyStories($cardId: ID!) {\n    cardStories(cardId: $cardId) {\n      wordStory\n      kanji {\n        kanji\n        learned\n        meaningStory\n        readings { reading sounds story }\n      }\n    }\n  }\n": types.StudyStoriesDocument,
    "\n  mutation SaveWordStory($input: SaveWordStoryInput!) {\n    saveWordStory(input: $input)\n  }\n": types.SaveWordStoryDocument,
    "\n  mutation SaveKanjiStory($input: SaveKanjiStoryInput!) {\n    saveKanjiStory(input: $input)\n  }\n": types.SaveKanjiStoryDocument,
    "\n  query StudyStats {\n    studyStats {\n      dueNow\n      newLeftToday\n      reviewedToday\n      cardsByState { new learning review relearning }\n      nextDueInSeconds\n      newCardsResetInSeconds\n    }\n  }\n": types.StudyStatsDocument,
    "\n  query StudyQueue($first: Int!) {\n    dueCards(first: $first) { edges { node { ...Study } } pageInfo { hasNextPage } }\n    newCards(first: $first) { edges { node { ...Study } } }\n  }\n  fragment Study on ScheduledCard {\n    card { id front back reading sentence inWord }\n    schedule { state }\n  }\n": types.StudyQueueDocument,
    "\n  mutation AnswerCard($input: AnswerCardInput!) {\n    answerCard(input: $input) { cardId state due lastReview }\n  }\n": types.AnswerCardDocument,
    "\n  mutation Register($input: RegisterInput!) {\n    register(input: $input) { id }\n  }\n": types.RegisterDocument,
    "\n  mutation Login($input: LoginInput!) {\n    login(input: $input) { token }\n  }\n": types.LoginDocument,
};

/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query Cards($deckId: ID!) {\n    cards(deckId: $deckId) { id front back reading sentence inWord }\n  }\n"): typeof import('./graphql').CardsDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation CreateCard($input: CreateCardInput!) {\n    createCard(input: $input) { id front back reading sentence inWord }\n  }\n"): typeof import('./graphql').CreateCardDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation UpdateCard($input: UpdateCardInput!) {\n    updateCard(input: $input) { id front back reading sentence inWord }\n  }\n"): typeof import('./graphql').UpdateCardDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation DeleteCard($cardId: ID!) {\n    deleteCard(cardId: $cardId)\n  }\n"): typeof import('./graphql').DeleteCardDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query Decks {\n    decks { id name cardCount }\n  }\n"): typeof import('./graphql').DecksDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation CreateDeck($input: CreateDeckInput!) {\n    createDeck(input: $input) { id name cardCount }\n  }\n"): typeof import('./graphql').CreateDeckDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation RenameDeck($input: RenameDeckInput!) {\n    renameDeck(input: $input) { id name cardCount }\n  }\n"): typeof import('./graphql').RenameDeckDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query SearchDictionary($text: String!) {\n    searchDictionary(text: $text) {\n      sourceDate\n      hasMore\n      kanjiSourceDate\n      kanji { literal meanings status }\n      entries {\n        id\n        forms { front reading common notes parts { kanji reading } }\n        meanings { wordTypes notes glosses onlyFor }\n        savedInDeckIds\n      }\n    }\n  }\n"): typeof import('./graphql').SearchDictionaryDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query KanjiPage($kanji: String!) {\n    kanjiPage(kanji: $kanji) {\n      meanings\n      onReadings\n      kunReadings\n      kanjiSourceDate\n      progress\n      kanjiCardId\n      meaningStory\n      readings {\n        reading\n        story\n        words { cardId front reading back sounds }\n      }\n      otherWords { cardId front reading back sounds }\n      hasMore\n    }\n  }\n"): typeof import('./graphql').KanjiPageDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query MyKanji {\n    myKanji {\n      kanjiSourceDate\n      kanji { kanji meaning wordCount progress }\n    }\n  }\n"): typeof import('./graphql').MyKanjiDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query CardStories($cardId: ID!) {\n    cardStories(cardId: $cardId) {\n      card { id deckId front back reading inWord }\n      wordStory\n      kanji {\n        kanji\n        meanings\n        meaningStory\n        readings { reading sounds story }\n      }\n      kanjiSourceDate\n    }\n  }\n"): typeof import('./graphql').CardStoriesDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query StudyStories($cardId: ID!) {\n    cardStories(cardId: $cardId) {\n      wordStory\n      kanji {\n        kanji\n        learned\n        meaningStory\n        readings { reading sounds story }\n      }\n    }\n  }\n"): typeof import('./graphql').StudyStoriesDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation SaveWordStory($input: SaveWordStoryInput!) {\n    saveWordStory(input: $input)\n  }\n"): typeof import('./graphql').SaveWordStoryDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation SaveKanjiStory($input: SaveKanjiStoryInput!) {\n    saveKanjiStory(input: $input)\n  }\n"): typeof import('./graphql').SaveKanjiStoryDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query StudyStats {\n    studyStats {\n      dueNow\n      newLeftToday\n      reviewedToday\n      cardsByState { new learning review relearning }\n      nextDueInSeconds\n      newCardsResetInSeconds\n    }\n  }\n"): typeof import('./graphql').StudyStatsDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  query StudyQueue($first: Int!) {\n    dueCards(first: $first) { edges { node { ...Study } } pageInfo { hasNextPage } }\n    newCards(first: $first) { edges { node { ...Study } } }\n  }\n  fragment Study on ScheduledCard {\n    card { id front back reading sentence inWord }\n    schedule { state }\n  }\n"): typeof import('./graphql').StudyQueueDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation AnswerCard($input: AnswerCardInput!) {\n    answerCard(input: $input) { cardId state due lastReview }\n  }\n"): typeof import('./graphql').AnswerCardDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation Register($input: RegisterInput!) {\n    register(input: $input) { id }\n  }\n"): typeof import('./graphql').RegisterDocument;
/**
 * The gql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function gql(source: "\n  mutation Login($input: LoginInput!) {\n    login(input: $input) { token }\n  }\n"): typeof import('./graphql').LoginDocument;


export function gql(source: string) {
  return (documents as any)[source] ?? {};
}
