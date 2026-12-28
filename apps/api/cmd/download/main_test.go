package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/aws/aws-lambda-go/lambda"
)

type publisher struct {
	content []byte
	err     error
}

func (p publisher) Fetch(context.Context, int64) ([]byte, error) { return p.content, p.err }

type files struct{}

func (files) Save(context.Context, string, []byte) error { return nil }

type fixedClock struct{}

func (fixedClock) Now() time.Time { return time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC) }

// covers: spec 0009 AC-1. Through the Lambda library, with input that is ignored.
func TestHandle(t *testing.T) {
	var packed bytes.Buffer
	if err := gzip.NewWriter(&packed).Close(); err != nil {
		t.Fatal(err)
	}

	run := func(p publisher) ([]byte, error) {
		service := services.NewDownloadService(p, files{}, fixedClock{})
		return lambda.NewHandler(handle(service)).Invoke(context.Background(), []byte(`{"file":"other.gz"}`))
	}

	reply, err := run(publisher{content: packed.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	var got result
	if err := json.Unmarshal(reply, &got); err != nil {
		t.Fatal(err)
	}
	if got != (result{File: "updates/JMdict_e-2026-12-28.gz", Bytes: packed.Len()}) || !strings.Contains(string(reply), `"file":`) {
		t.Errorf("reply = %s", reply)
	}

	errNetwork := errors.New("the network is down")
	if _, err := run(publisher{err: errNetwork}); !errors.Is(err, errNetwork) {
		t.Errorf("error = %v, want %v", err, errNetwork)
	}
}

// covers: spec 0009 AC-1. The workflow hands the name of the file to the load, and
// finds it in this reply only by the name of its field.
//
// Go doesn't notice changes to files outside the module, so after editing the
// workflow run this with -count=1, as CI does.
func TestResult_HasWhatTheWorkflowReads(t *testing.T) {
	content, err := os.ReadFile("../../../../infrastructure/production/dictionary_update.asl.json")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		States struct {
			Download struct {
				Output map[string]string
				Next   string
			}
		}
	}
	if err := json.Unmarshal(content, &workflow); err != nil {
		t.Fatal(err)
	}
	download := workflow.States.Download

	field, isReply := strings.CutPrefix(download.Output["file"], "{% $states.result.Payload.")
	field, isWhole := strings.CutSuffix(field, " %}")
	if !isReply || !isWhole || download.Next != "Load" {
		t.Fatalf("Download passes on %q to %q", download.Output["file"], download.Next)
	}

	reply, err := json.Marshal(result{File: "updates/a.gz"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(reply, &got); err != nil {
		t.Fatal(err)
	}
	if got[field] != "updates/a.gz" {
		t.Errorf("the workflow reads %q, and the reply is %s", field, reply)
	}
}

// covers: spec 0009 AC-1. The function starts this program from the image it shares
// with cmd/migrate, and gives it the bucket. Run with -count=1, as above.
func TestFunction_StartsThisProgram(t *testing.T) {
	dockerfile, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	functions, err := os.ReadFile("../../../../infrastructure/production/functions.tf")
	if err != nil {
		t.Fatal(err)
	}
	// submatch returns the part in brackets of the only match.
	submatch := func(content []byte, pattern string) string {
		t.Helper()
		found := regexp.MustCompile(pattern).FindAllSubmatch(content, -1)
		if len(found) != 1 {
			t.Fatalf("%d matches for %s, want 1", len(found), pattern)
		}
		return string(found[0][1])
	}

	program := submatch(dockerfile, `(?m)^COPY --from=build /out/download (\S+)`)
	if got := submatch(functions, `(?m)^[ \t]*entry_point\s*=\s*\["([^"]*)"\]`); got != program {
		t.Errorf("the function starts %q, and the image has %q", got, program)
	}

	// The block ends at the first bracket that starts a line.
	block := submatch(functions, `(?ms)^resource "aws_lambda_function" "download" \{(.*?)^\}`)
	if !regexp.MustCompile(`(?m)^[ \t]*variables\s*=\s*\{\s*` + bucketSetting + `\s*=`).MatchString(block) {
		t.Errorf("functions.tf doesn't give the function %s", bucketSetting)
	}
}
