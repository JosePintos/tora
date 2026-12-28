// Command download is the AWS Lambda function that saves the newest JMdict or
// KANJIDIC2 file in the dictionary bucket. The weekly update runs it for each of
// them, and then cmd/migrate loads the file (docs/specs/_root/0009-dictionary-updates
// and 0010-kanji-before-words).
//
// It has internet access, so it must never get the settings of the database. It
// connects its adapters itself, because bootstrap must not import s3file.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/edrdg"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/s3file"
	"github.com/JosePintos/tora/apps/api/internal/platform/clock"
	"github.com/aws/aws-lambda-go/lambda"
)

// bucketSetting is the name of the setting in infrastructure/production/functions.tf.
const bucketSetting = "DICTIONARY_BUCKET"

var errUnknownDictionary = errors.New("dictionary must be words or kanji")

// event only picks one of two fixed files, so nothing that a caller sends can
// change where a file comes from.
type event struct {
	Dictionary string `json:"dictionary"` // left out: words
}

type result struct {
	File  string `json:"file"`
	Bytes int    `json:"bytes"`
}

func handle(words, kanji *services.DownloadService) func(context.Context, event) (*result, error) {
	return func(ctx context.Context, e event) (*result, error) {
		var service *services.DownloadService
		switch e.Dictionary {
		case "", "words":
			service = words
		case "kanji":
			service = kanji
		default:
			return nil, errUnknownDictionary
		}
		saved, err := service.Download(ctx)
		if err != nil {
			return nil, err
		}
		return &result{File: saved.File, Bytes: saved.Bytes}, nil
	}
}

func main() {
	bucket := os.Getenv(bucketSetting)
	if bucket == "" {
		fmt.Fprintln(os.Stderr, bucketSetting+" must be set")
		os.Exit(1)
	}
	files, now := s3file.Bucket(bucket), clock.System{}
	lambda.Start(handle(
		services.NewDownloadService(edrdg.NewWords(), services.WordsFile, files, now),
		services.NewDownloadService(edrdg.NewKanji(), services.KanjiFile, files, now),
	))
}
