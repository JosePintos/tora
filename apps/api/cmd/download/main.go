// Command download is the AWS Lambda function that saves the newest JMdict file in
// the dictionary bucket. The weekly update runs it first, and then cmd/migrate
// loads the file (docs/specs/_root/0009-dictionary-updates).
//
// It has internet access, so it must never get the settings of the database. It
// connects its adapters itself, because bootstrap must not import s3file.
package main

import (
	"context"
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

type result struct {
	File  string `json:"file"`
	Bytes int    `json:"bytes"`
}

// handle takes no event, so nothing that a caller sends can change what it does.
func handle(service *services.DownloadService) func(context.Context) (*result, error) {
	return func(ctx context.Context) (*result, error) {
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
	lambda.Start(handle(services.NewDownloadService(edrdg.New(), s3file.Bucket(bucket), clock.System{})))
}
