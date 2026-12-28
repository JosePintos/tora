package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/jmdict"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/kanjidic"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/JosePintos/tora/apps/api/internal/platform/dbadmin"
	"github.com/aws/aws-lambda-go/lambda"
)

// mockAdmin records which task ran. Every task fails with err when it is set.
type mockAdmin struct {
	calls []string
	err   error
}

func (m *mockAdmin) Migrate(_ context.Context, appPassword string) (dbadmin.Status, error) {
	m.calls = append(m.calls, "migrate "+appPassword)
	return dbadmin.Status{Version: 7}, m.err
}

func (m *mockAdmin) Status() (dbadmin.Status, error) {
	m.calls = append(m.calls, "status")
	return dbadmin.Status{Version: 7, Dirty: true}, m.err
}

func (m *mockAdmin) Force(version int) (dbadmin.Status, error) {
	m.calls = append(m.calls, "force")
	return dbadmin.Status{Version: version}, m.err
}

func (m *mockAdmin) Verify(_ context.Context, host string) (map[string]int64, error) {
	m.calls = append(m.calls, "verify "+host)
	return map[string]int64{"users": 1}, m.err
}

func TestHandle(t *testing.T) {
	errDatabase := errors.New("database is down")

	for _, tt := range []struct {
		name     string
		operator bool
		event    string
		adminErr error
		want     string // the JSON reply
		wantErr  error
		wantCall string // the only task that may run; "" means none
	}{
		{name: "migrate", event: `{}`, want: `{"version":7}`, wantCall: "migrate app-password"},
		{name: "migrate reports a failure", event: `{}`, adminErr: errDatabase, wantErr: errDatabase, wantCall: "migrate app-password"},
		{name: "migrate refuses status", event: `{"action":"status"}`, wantErr: errOperatorOnly},
		{name: "migrate refuses force", event: `{"action":"force","version":1}`, wantErr: errOperatorOnly},
		{name: "migrate refuses verify", event: `{"action":"verify"}`, wantErr: errOperatorOnly},
		{name: "migrate refuses create_user", event: `{"action":"create_user","username":"a","password":"b"}`, wantErr: errOperatorOnly},

		{name: "migrate refuses load_dictionary", event: `{"action":"load_dictionary","file":"JMdict_e.gz"}`, wantErr: errOperatorOnly},
		{name: "migrate refuses measure_dictionary", event: `{"action":"measure_dictionary"}`, wantErr: errOperatorOnly},
		{name: "migrate refuses update_dictionary", event: `{"action":"update_dictionary","file":"updates/a.gz"}`, wantErr: errOperatorOnly},

		{name: "migrate refuses load_kanji", event: `{"action":"load_kanji","file":"kanjidic2.xml.gz"}`, wantErr: errOperatorOnly},
		{name: "migrate refuses update_kanji", event: `{"action":"update_kanji","file":"updates/a.gz"}`, wantErr: errOperatorOnly},

		{name: "status", operator: true, event: `{"action":"status"}`, want: `{"version":7,"dirty":true}`, wantCall: "status"},
		{name: "force", operator: true, event: `{"action":"force","version":6}`, want: `{"version":6}`, wantCall: "force"},
		{name: "force to nothing applied", operator: true, event: `{"action":"force","version":0}`, want: `{"version":0}`, wantCall: "force"},
		{name: "force without a version", operator: true, event: `{"action":"force"}`, wantErr: errVersionMissing},
		{name: "verify", operator: true, event: `{"action":"verify","host":"copy"}`, want: `{"rows":{"users":1}}`, wantCall: "verify copy"},
		{name: "create_user", operator: true, event: `{"action":"create_user","username":"jose","password":"secret"}`, want: `{"id":"id of jose/secret"}`},
		{name: "load_dictionary", operator: true, event: `{"action":"load_dictionary","file":"JMdict_e.gz"}`,
			want: `{"sourceDate":"2026-12-01","entries":3,"terms":5,"bytes":7,"seconds":1.5,"skipped":1,"cardsWithoutEntry":0}`, wantCall: "load JMdict_e.gz {AllowSmaller:false AllowOlder:false SkipUnchanged:false}"},
		{name: "load_dictionary allows smaller, and passes on a warning", operator: true, event: `{"action":"load_dictionary","file":"warn","allowSmaller":true}`,
			want: `{"sourceDate":"2026-12-01","entries":3,"terms":5,"bytes":7,"seconds":1.5,"skipped":1,"cardsWithoutEntry":0,"warning":"not cleaned up"}`, wantCall: "load warn {AllowSmaller:true AllowOlder:false SkipUnchanged:false}"},
		{name: "load_dictionary allows older, and reports a failure", operator: true, event: `{"action":"load_dictionary","file":"a","allowOlder":true}`,
			adminErr: errDatabase, wantErr: errDatabase, wantCall: "load a {AllowSmaller:false AllowOlder:true SkipUnchanged:false}"},
		{name: "load_dictionary without a file", operator: true, event: `{"action":"load_dictionary"}`, wantErr: errFileMissing},
		{name: "load_kanji", operator: true, event: `{"action":"load_kanji","file":"k.gz"}`,
			want: `{"sourceDate":"2026-12-28","kanji":13108,"seconds":1.5}`, wantCall: "kanji k.gz {AllowSmaller:false AllowOlder:false SkipUnchanged:false}"},
		{name: "load_kanji allows smaller and older, and reports a failure", operator: true, event: `{"action":"load_kanji","file":"k","allowSmaller":true,"allowOlder":true}`,
			adminErr: errDatabase, wantErr: errDatabase, wantCall: "kanji k {AllowSmaller:true AllowOlder:true SkipUnchanged:false}"},
		{name: "load_kanji without a file", operator: true, event: `{"action":"load_kanji"}`, wantErr: errFileMissing},
		{name: "operator refuses update_kanji", operator: true, event: `{"action":"update_kanji","file":"updates/a.gz"}`, wantErr: errUnknownAction},
		{name: "measure_dictionary", operator: true, event: `{"action":"measure_dictionary"}`,
			want: `{"searches":1000,"p50Ms":1.25,"p95Ms":20,"maxMs":90,"slowest":"し","bytes":7}`, wantCall: "measure"},
		{name: "measure_dictionary reports a failure", operator: true, event: `{"action":"measure_dictionary"}`, adminErr: errDatabase, wantErr: errDatabase, wantCall: "measure"},
		{name: "operator refuses update_dictionary", operator: true, event: `{"action":"update_dictionary","file":"updates/a.gz"}`, wantErr: errUnknownAction},
		{name: "operator refuses to migrate", operator: true, event: `{}`, wantErr: errUnknownAction},
		{name: "operator reports a failure", operator: true, event: `{"action":"status"}`, adminErr: errDatabase, wantErr: errDatabase, wantCall: "status"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			admin := &mockAdmin{err: tt.adminErr}
			h := handler{
				admin:       admin,
				appPassword: "app-password",
				createUser: func(_ context.Context, username, password string) (string, error) {
					if !tt.operator {
						t.Error("createUser ran without operator actions")
					}
					return "id of " + username + "/" + password, nil
				},
				loadDictionary: func(_ context.Context, file string, options services.LoadOptions) (*services.LoadResult, error) {
					admin.calls = append(admin.calls, fmt.Sprintf("load %s %+v", file, options))
					result := &services.LoadResult{
						SourceDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
						Replaced:   ports.Replaced{Entries: 3, Terms: 5, Skipped: 1, Bytes: 7},
						Duration:   1500 * time.Millisecond,
					}
					if file == "warn" {
						result.Warning = errors.New("not cleaned up")
					}
					return result, tt.adminErr
				},
				loadKanji: func(_ context.Context, file string, options services.LoadOptions) (*services.KanjiLoadResult, error) {
					admin.calls = append(admin.calls, fmt.Sprintf("kanji %s %+v", file, options))
					return loadedKanji(), tt.adminErr
				},
				measureDictionary: func(context.Context) (*services.Measurement, error) {
					admin.calls = append(admin.calls, "measure")
					return &services.Measurement{
						Searches: 1000, P50: 1250 * time.Microsecond, P95: 20 * time.Millisecond, Max: 90 * time.Millisecond,
						Slowest: "し", Bytes: 7,
					}, tt.adminErr
				},
				countCardsWithoutEntry: func(context.Context) (int, error) { return 0, nil },
			}
			if tt.operator {
				h.mode = modeOperator
			}
			var e event
			if err := json.Unmarshal([]byte(tt.event), &e); err != nil {
				t.Fatal(err)
			}

			got, err := h.handle(context.Background(), e)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil {
				reply, err := json.Marshal(got)
				if err != nil {
					t.Fatal(err)
				}
				if string(reply) != tt.want {
					t.Errorf("reply = %s, want %s", reply, tt.want)
				}
			}
			if tt.wantCall == "" && len(admin.calls) != 0 || tt.wantCall != "" && (len(admin.calls) != 1 || admin.calls[0] != tt.wantCall) {
				t.Errorf("tasks run = %q, want %q", admin.calls, tt.wantCall)
			}
		})
	}
}

// covers: spec 0008 AC-16. Only this action needs the bucket.
func TestLoadDictionary_WithoutBucket(t *testing.T) {
	result, err := loadDictionary(&config.Config{}, "")(context.Background(), "JMdict_e.gz", services.LoadOptions{})
	if result != nil || !errors.Is(err, errBucketMissing) {
		t.Errorf("loadDictionary() = %+v, %v, want %v", result, err, errBucketMissing)
	}
}

func TestReadMode(t *testing.T) {
	for _, tt := range []struct {
		operator, dictionary string
		want                 mode
		wantErr              error
	}{
		{"", "", modeMigrate, nil},
		{"true", "", modeOperator, nil},
		{"", "true", modeDictionary, nil},
		{"yes", "1", modeMigrate, nil},
		{"true", "true", 0, errTwoModes},
	} {
		if got, err := readMode(tt.operator, tt.dictionary); got != tt.want || !errors.Is(err, tt.wantErr) {
			t.Errorf("readMode(%q, %q) = %v, %v, want %v, %v", tt.operator, tt.dictionary, got, err, tt.want, tt.wantErr)
		}
	}
}

// loaded is the result of a load that worked.
func loaded() *services.LoadResult {
	return &services.LoadResult{
		SourceDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		Replaced:   ports.Replaced{Entries: 3, Terms: 5, Skipped: 1, Bytes: 7},
		Duration:   1500 * time.Millisecond,
	}
}

func loadedKanji() *services.KanjiLoadResult {
	return &services.KanjiLoadResult{
		SourceDate: time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC),
		Kanji:      13108,
		Duration:   1500 * time.Millisecond,
	}
}

// covers: spec 0010 AC-18
func TestHandle_UpdateKanji(t *testing.T) {
	for _, tt := range []struct {
		name    string
		event   string
		load    *services.KanjiLoadResult
		want    string
		wantErr error
	}{
		{name: "a new version", event: `{"action":"update_kanji","file":"updates/k.gz"}`, load: loadedKanji(),
			want: `{"sourceDate":"2026-12-28","unchanged":false,"kanji":13108,"seconds":1.5}`},
		{name: "unchanged", event: `{"action":"update_kanji","file":"updates/k.gz"}`,
			load: &services.KanjiLoadResult{SourceDate: loadedKanji().SourceDate, Unchanged: true},
			want: `{"sourceDate":"2026-12-28","unchanged":true}`},
		{name: "load_kanji", event: `{"action":"load_kanji","file":"k"}`, wantErr: errDictionaryOnly},
		{name: "without a file", event: `{"action":"update_kanji"}`, wantErr: errFileMissing},
		{name: "allow smaller", event: `{"action":"update_kanji","file":"k","allowSmaller":true}`, wantErr: errChecksStayOn},
		{name: "allow older", event: `{"action":"update_kanji","file":"k","allowOlder":true}`, wantErr: errChecksStayOn},
	} {
		t.Run(tt.name, func(t *testing.T) {
			didLoad := false
			h := handler{mode: modeDictionary, loadKanji: func(_ context.Context, file string, options services.LoadOptions) (*services.KanjiLoadResult, error) {
				didLoad = true
				if file != "updates/k.gz" || options != (services.LoadOptions{SkipUnchanged: true}) {
					t.Errorf("loaded %q with %+v", file, options)
				}
				return tt.load, nil
			}}
			var e event
			if err := json.Unmarshal([]byte(tt.event), &e); err != nil {
				t.Fatal(err)
			}

			got, err := h.handle(context.Background(), e)

			if !errors.Is(err, tt.wantErr) || didLoad != (tt.wantErr == nil) {
				t.Fatalf("error = %v, loaded = %v, want %v", err, didLoad, tt.wantErr)
			}
			if tt.wantErr == nil {
				if reply, err := json.Marshal(got); err != nil || string(reply) != tt.want {
					t.Errorf("reply = %s, %v, want %s", reply, err, tt.want)
				}
			}
		})
	}
}

// covers: spec 0009 AC-3, AC-5, AC-7, AC-8, AC-10, AC-11
func TestHandle_DictionaryActions(t *testing.T) {
	errDatabase := errors.New("database is down")
	unchanged := &services.LoadResult{SourceDate: loaded().SourceDate, Unchanged: true}
	notClean := loaded()
	notClean.Warning = errors.New("not cleaned up")
	const values = `"entries":3,"terms":5,"bytes":7,"seconds":1.5,"skipped":1`
	const countFailed = "the dictionary is loaded, but counting the cards without an entry failed: database is down"

	for _, tt := range []struct {
		name     string
		event    string
		load     *services.LoadResult
		count    int
		countErr error
		ageErr   error
		want     string
		wantErr  error
		wantLoad bool
		wantLog  string
	}{
		{name: "update", event: `{"action":"update_dictionary","file":"updates/a.gz"}`, load: loaded(), count: 2, wantLoad: true,
			want: `{"sourceDate":"2026-12-01","unchanged":false,` + values + `,"cardsWithoutEntry":2}`},
		{name: "no card is affected", event: `{"action":"update_dictionary","file":"updates/a.gz"}`, load: loaded(), wantLoad: true,
			want: `{"sourceDate":"2026-12-01","unchanged":false,` + values + `,"cardsWithoutEntry":0}`},
		{name: "unchanged", event: `{"action":"update_dictionary","file":"updates/a.gz"}`, load: unchanged, count: 2, wantLoad: true,
			want: `{"sourceDate":"2026-12-01","unchanged":true}`},
		{name: "the count fails", event: `{"action":"update_dictionary","file":"updates/a.gz"}`, load: loaded(), countErr: errDatabase, wantLoad: true,
			want: `{"sourceDate":"2026-12-01","unchanged":false,` + values + `,"warning":"` + countFailed + `"}`},
		{name: "the count and the cleanup fail", event: `{"action":"update_dictionary","file":"updates/a.gz"}`, load: notClean, countErr: errDatabase, wantLoad: true,
			want: `{"sourceDate":"2026-12-01","unchanged":false,` + values + `,"warning":"not cleaned up; ` + countFailed + `"}`},
		{name: "age", event: `{"action":"check_dictionary_age"}`, want: `{"sourceDate":"2026-12-01","ageDays":22}`, wantLog: "{\"dictionaryAgeDays\":22}\n"},
		// No line, so the alarm sees a check that stopped.
		{name: "age without a dictionary", event: `{"action":"check_dictionary_age"}`, ageErr: services.ErrNoDictionary, wantErr: services.ErrNoDictionary},

		{name: "an empty event", event: `{}`, wantErr: errDictionaryOnly},
		{name: "create_user", event: `{"action":"create_user","username":"a","password":"b"}`, wantErr: errDictionaryOnly},
		{name: "force", event: `{"action":"force","version":1}`, wantErr: errDictionaryOnly},
		{name: "load_dictionary", event: `{"action":"load_dictionary","file":"a"}`, wantErr: errDictionaryOnly},
		{name: "without a file", event: `{"action":"update_dictionary"}`, wantErr: errFileMissing},
		{name: "allow smaller", event: `{"action":"update_dictionary","file":"a","allowSmaller":true}`, wantErr: errChecksStayOn},
		{name: "allow older", event: `{"action":"update_dictionary","file":"a","allowOlder":true}`, wantErr: errChecksStayOn},
	} {
		t.Run(tt.name, func(t *testing.T) {
			admin := &mockAdmin{}
			var log bytes.Buffer
			didLoad := false
			h := handler{
				admin: admin,
				mode:  modeDictionary,
				createUser: func(context.Context, string, string) (string, error) {
					t.Error("createUser ran")
					return "", nil
				},
				loadDictionary: func(_ context.Context, file string, options services.LoadOptions) (*services.LoadResult, error) {
					didLoad = true
					if file != "updates/a.gz" || options != (services.LoadOptions{SkipUnchanged: true}) {
						t.Errorf("loaded %q with %+v", file, options)
					}
					return tt.load, nil
				},
				countCardsWithoutEntry: func(context.Context) (int, error) { return tt.count, tt.countErr },
				dictionaryAge: func(context.Context) (*services.Age, error) {
					return &services.Age{SourceDate: loaded().SourceDate, Days: 22}, tt.ageErr
				},
				log: &log,
			}
			var e event
			if err := json.Unmarshal([]byte(tt.event), &e); err != nil {
				t.Fatal(err)
			}

			got, err := h.handle(context.Background(), e)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil {
				reply, err := json.Marshal(got)
				if err != nil || string(reply) != tt.want {
					t.Errorf("reply = %s, %v\nwant    %s", reply, err, tt.want)
				}
			}
			if didLoad != tt.wantLoad || log.String() != tt.wantLog {
				t.Errorf("loaded = %v, log = %q", didLoad, log.String())
			}
			if len(admin.calls) != 0 {
				t.Errorf("ran %q on the database", admin.calls)
			}
		})
	}
}

// covers: spec 0009 AC-8. The count gives up while there is still time to reply.
func TestReportLoad_LeavesTime(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), ports.TimeToReport+50*time.Millisecond)
	defer cancel()
	h := handler{countCardsWithoutEntry: func(ctx context.Context) (int, error) {
		<-ctx.Done()
		return 0, ctx.Err()
	}}

	result := h.reportLoad(ctx, loaded())

	if ctx.Err() != nil {
		t.Error("the function ran out of time")
	}
	if result.CardsWithoutEntry != nil || !strings.Contains(result.Warning, context.DeadlineExceeded.Error()) || result.Entries != 3 {
		t.Errorf("result = %+v, want the load with a warning", result)
	}
}

// lambdaErrorType runs the handler as Lambda does, against a runtime that sends
// one event, and returns the error type of the reply. Step Functions reads this
// name, and the library makes it only on this path.
func lambdaErrorType(t *testing.T, h handler, event string) string {
	t.Helper()
	types := make(chan string, 1)
	var sent atomic.Bool
	runtime := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/invocation/next") && !sent.Swap(true):
			w.Header().Set("Lambda-Runtime-Aws-Request-Id", "1")
			w.Header().Set("Lambda-Runtime-Deadline-Ms", strconv.FormatInt(time.Now().Add(time.Hour).UnixMilli(), 10))
			_, _ = io.WriteString(w, event)
		case strings.HasSuffix(r.URL.Path, "/invocation/next"):
			// The library ends the program when the runtime stops, so this waits
			// until the tests are over, and the server is never closed.
			select {}
		default:
			var reply struct {
				ErrorType string `json:"errorType"`
			}
			if err := json.NewDecoder(r.Body).Decode(&reply); err != nil {
				t.Error(err)
			}
			w.WriteHeader(http.StatusAccepted)
			types <- reply.ErrorType
		}
	}))
	t.Setenv("AWS_LAMBDA_RUNTIME_API", strings.TrimPrefix(runtime.URL, "http://"))
	go lambda.Start(h.handle)

	select {
	case got := <-types:
		return got
	case <-time.After(10 * time.Second):
		t.Fatal("no reply")
		return ""
	}
}

// covers: spec 0010 AC-18
func TestUpdateKanji_RefusesAFileOnlyOnce(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
		want bool
	}{
		{"too small", fmt.Errorf("load: %w", domain.ErrTooSmall), true},
		{"no readings", fmt.Errorf("read kanji: %w", domain.ErrNoReading), true},
		{"not KANJIDIC2", kanjidic.ErrNotKanjidic, true},
		{"no date", kanjidic.ErrNoDate, true},
		{"cut off", kanjidic.ErrCutOff, true},
		{"another load runs", ports.ErrLoadRunning, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := handler{mode: modeDictionary, loadKanji: func(context.Context, string, services.LoadOptions) (*services.KanjiLoadResult, error) {
				return nil, tt.err
			}}
			got := lambdaErrorType(t, h, `{"action":"update_kanji","file":"updates/k.gz"}`)
			if (got == "LoadRefused") != tt.want {
				t.Errorf("error type = %q, want LoadRefused: %v", got, tt.want)
			}
		})
	}
}

// covers: spec 0009 AC-4
func TestUpdateDictionary_RefusesAFileOnlyOnce(t *testing.T) {
	const brokenInTheMiddle = `<!DOCTYPE JMdict []><!-- JMdict created: 2026-12-01 --><JMdict>
		<entry><ent_seq>1</ent_seq><r_ele><reb>あ</reb></r_ele><sense><gloss>a</gloss></sense></entry>
		<entry></r_ele></entry></JMdict>`

	for _, tt := range []struct {
		name string
		load func() error
		want bool
	}{
		{"too small", func() error { return fmt.Errorf("load: %w", domain.ErrTooSmall) }, true},
		{"older", func() error { return domain.ErrOlder }, true},
		{"no entries", func() error { return domain.ErrNoEntries }, true},
		{"not JMdict", func() error { return jmdict.ErrNotJMdict }, true},
		{"no date", func() error { return jmdict.ErrNoDate }, true},
		{"cut off", func() error { return jmdict.ErrCutOff }, true},
		{"broken XML in the middle", func() error {
			reader, err := jmdict.New(strings.NewReader(brokenInTheMiddle))
			for err == nil {
				_, err = reader.Next()
			}
			return fmt.Errorf("read dictionary: %w", err)
		}, true},
		{"another load runs", func() error { return ports.ErrLoadRunning }, false},
		{"the database is down", func() error { return errors.New("connection refused") }, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			h := handler{mode: modeDictionary, loadDictionary: func(context.Context, string, services.LoadOptions) (*services.LoadResult, error) {
				return nil, tt.load()
			}}
			got := lambdaErrorType(t, h, `{"action":"update_dictionary","file":"updates/a.gz"}`)
			if (got == "LoadRefused") != tt.want {
				t.Errorf("error type = %q, want LoadRefused: %v", got, tt.want)
			}
		})
	}
}

// fakeS3 answers every request to S3 with reply, with the settings that Lambda
// gives and none from this machine.
func fakeS3(t *testing.T, reply http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(reply)
	t.Cleanup(server.Close)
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
}

// covers: spec 0009 AC-4. A download from S3 that stops halfway isn't a bad file.
func TestLoadDictionary_DroppedConnection(t *testing.T) {
	fakeS3(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "1000")
		_, _ = io.WriteString(w, "<JMdict>")
	})

	_, err := loadDictionary(&config.Config{}, "words")(context.Background(), "updates/a.gz", services.LoadOptions{})

	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("error = %v, want %v", err, io.ErrUnexpectedEOF)
	}
	var refused LoadRefused
	if errors.As(markRefused(err), &refused) {
		t.Errorf("%v is marked as refused, so it would never be tried again", err)
	}
}

// covers: spec 0010 AC-18. None of these gets as far as the database.
func TestLoadKanji_BadFile(t *testing.T) {
	if _, err := loadKanji(&config.Config{}, "")(context.Background(), "k.gz", services.LoadOptions{}); !errors.Is(err, errBucketMissing) {
		t.Errorf("without a bucket: error = %v, want %v", err, errBucketMissing)
	}

	fakeS3(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "<JMdict></JMdict>") })
	if _, err := loadKanji(&config.Config{}, "words")(context.Background(), "k.gz", services.LoadOptions{}); !errors.Is(err, kanjidic.ErrNotKanjidic) {
		t.Errorf("the words instead of the kanji: error = %v, want %v", err, kanjidic.ErrNotKanjidic)
	}
}

// covers: spec 0009 AC-5. Neither file gets as far as the database.
func TestLoadDictionary_BadFile(t *testing.T) {
	for _, tt := range []struct {
		name  string
		bytes int
		want  error
	}{
		// Not too large, so the next check refuses it.
		{"exactly the limit, but no dictionary", services.MaxFileBytes, jmdict.ErrNotJMdict},
		{"one byte too many", services.MaxFileBytes + 1, errFileTooLarge},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fakeS3(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write(bytes.Repeat([]byte("a"), tt.bytes))
			})

			result, err := loadDictionary(&config.Config{}, "words")(context.Background(), "updates/a.gz", services.LoadOptions{})

			if result != nil || !errors.Is(err, tt.want) {
				t.Errorf("loadDictionary() = %+v, %v, want %v", result, err, tt.want)
			}
		})
	}
}

type brokenLog struct{ err error }

func (b brokenLog) Write([]byte) (int, error) { return 0, b.err }

// covers: spec 0009 AC-10. Without the line there is no metric, so the check must
// not look like it worked.
func TestAgeCheck_ReportsALineItCouldNotWrite(t *testing.T) {
	errLog := errors.New("the log is closed")
	h := handler{
		mode:          modeDictionary,
		dictionaryAge: func(context.Context) (*services.Age, error) { return &services.Age{Days: 22}, nil },
		log:           brokenLog{errLog},
	}
	if got, err := h.handle(context.Background(), event{Action: "check_dictionary_age"}); got != nil || !errors.Is(err, errLog) {
		t.Errorf("handle() = %+v, %v, want %v", got, err, errLog)
	}
}
