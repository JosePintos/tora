// Package s3file opens a dictionary file in a private S3 bucket. It is the only
// place that imports the S3 library.
//
// Only cmd/migrate may import it. The API never loads a dictionary, so bootstrap
// must not either, or the API image gets the library too.
package s3file

import (
	"context"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Open starts to download a file. The caller reads it piece by piece, and closes
// it. The region and the rights come from the environment, as Lambda sets them.
func Open(ctx context.Context, bucket, name string) (io.ReadCloser, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the AWS settings: %w", err)
	}
	object, err := s3.NewFromConfig(cfg).GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(name),
	})
	if err != nil {
		// Without the right to list the bucket, S3 says "access denied" for a
		// file that doesn't exist, so a wrong name needs this hint.
		return nil, fmt.Errorf("open %q in the dictionary bucket, check that a file with this name is there: %w", name, err)
	}
	return object.Body, nil
}
