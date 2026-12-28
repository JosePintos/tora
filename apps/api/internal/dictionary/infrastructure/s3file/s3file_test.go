package s3file

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// fakeS3 answers like S3 for a bucket "words" that only holds JMdict_e.gz, and
// lets you add files under updates/. It returns what was added.
func fakeS3(t *testing.T) map[string]string {
	t.Helper()
	saved := map[string]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/words/updates/") {
			content, err := io.ReadAll(r.Body)
			if err != nil {
				t.Error(err)
			}
			saved[r.URL.Path] = string(content)
			return
		}
		if r.Method != http.MethodGet || r.URL.Path != "/words/JMdict_e.gz" {
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `<Error><Code>AccessDenied</Code><Message>Access Denied</Message></Error>`)
			return
		}
		_, _ = io.WriteString(w, "the file")
	}))
	t.Cleanup(server.Close)

	// The same settings that Lambda gives, and none from this machine.
	missing := filepath.Join(t.TempDir(), "none")
	for name, value := range map[string]string{
		"AWS_ENDPOINT_URL_S3":         server.URL,
		"AWS_REGION":                  "us-east-1",
		"AWS_ACCESS_KEY_ID":           "test",
		"AWS_SECRET_ACCESS_KEY":       "test",
		"AWS_SESSION_TOKEN":           "",
		"AWS_PROFILE":                 "",
		"AWS_CONFIG_FILE":             missing,
		"AWS_SHARED_CREDENTIALS_FILE": missing,
	} {
		t.Setenv(name, value)
	}
	return saved
}

// covers: spec 0009 AC-1
func TestSave(t *testing.T) {
	saved := fakeS3(t)

	if err := Bucket("words").Save(context.Background(), "updates/new.gz", []byte("the file")); err != nil {
		t.Fatal(err)
	}
	if got := saved["/words/updates/new.gz"]; got != "the file" || len(saved) != 1 {
		t.Errorf("saved %q", saved)
	}

	if err := Bucket("words").Save(context.Background(), "new.gz", []byte("the file")); err == nil || !strings.Contains(err.Error(), `"new.gz"`) {
		t.Errorf("error = %v, want one that names the file", err)
	}
}

// covers: spec 0008 AC-16
func TestOpen(t *testing.T) {
	fakeS3(t)

	file, err := Bucket("words").Open(context.Background(), "JMdict_e.gz")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	if content, err := io.ReadAll(file); err != nil || string(content) != "the file" {
		t.Errorf("read %q, %v", content, err)
	}
}

func TestOpen_MissingFile(t *testing.T) {
	fakeS3(t)

	file, err := Bucket("words").Open(context.Background(), "JMdict.gz")
	if err == nil {
		_ = file.Close()
		t.Fatal("no error for a file that isn't there")
	}
	// The owner reads this message, and S3's own one doesn't name the file.
	if !strings.Contains(err.Error(), `"JMdict.gz"`) {
		t.Errorf("error = %v, want one that names the file", err)
	}
}
