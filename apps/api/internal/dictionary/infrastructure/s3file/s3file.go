// Package s3file keeps dictionary files in a private S3 bucket. It is the only
// place that imports the S3 library.
//
// Only cmd/migrate and cmd/download may import it. The API never loads a
// dictionary, so bootstrap must not either, or the API image gets the library too.
package s3file

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Bucket is the name of the bucket. The region and the rights come from the
// environment, as Lambda sets them.
type Bucket string

// Open starts to download a file. The caller reads it piece by piece, and closes
// it.
func (b Bucket) Open(ctx context.Context, name string) (io.ReadCloser, error) {
	client, err := newClient(ctx)
	if err != nil {
		return nil, err
	}
	object, err := client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(string(b)),
		Key:    aws.String(name),
	})
	if err != nil {
		// Without the right to list the bucket, S3 says "access denied" for a
		// file that doesn't exist, so a wrong name needs this hint.
		return nil, fmt.Errorf("open %q in the dictionary bucket, check that a file with this name is there: %w", name, err)
	}
	return object.Body, nil
}

// Save stores a file, and replaces one with the same name. S3 keeps the whole file
// or nothing.
func (b Bucket) Save(ctx context.Context, name string, content []byte) error {
	client, err := newClient(ctx)
	if err != nil {
		return err
	}
	if _, err := client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(string(b)),
		Key:         aws.String(name),
		Body:        bytes.NewReader(content),
		ContentType: aws.String("application/gzip"),
	}); err != nil {
		return fmt.Errorf("save %q in the dictionary bucket: %w", name, err)
	}
	return nil
}

func newClient(ctx context.Context) (*s3.Client, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the AWS settings: %w", err)
	}
	return s3.NewFromConfig(cfg), nil
}

var _ ports.DictionaryFiles = Bucket("")
