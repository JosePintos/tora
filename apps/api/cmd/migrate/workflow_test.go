package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
)

// These tests read the real files that call this function. The two sides share
// only names, so no compiler notices when one of them changes.
//
// Go doesn't notice changes to files outside the module, so after editing one run
// these with -count=1, as CI does.

// readProduction returns a file of infrastructure/production.
func readProduction(t *testing.T, name string) []byte {
	t.Helper()
	content, err := fs.ReadFile(os.DirFS("../../../../infrastructure/production"), name)
	if err != nil {
		t.Fatal(err)
	}
	return content
}

type retrier struct {
	ErrorEquals     []string
	IntervalSeconds int
	MaxAttempts     *int
	BackoffRate     float64
}

type state struct {
	Next           string
	End            bool
	Arguments      struct{ Payload map[string]string }
	Assign         map[string]string
	Output         map[string]string
	TimeoutSeconds int
	Retry          []retrier
}

type workflow struct {
	StartAt        string
	TimeoutSeconds int
	States         map[string]state
}

func readWorkflow(t *testing.T) workflow {
	t.Helper()
	var w workflow
	if err := json.Unmarshal(readProduction(t, "dictionary_update.asl.json"), &w); err != nil {
		t.Fatal(err)
	}
	return w
}

// waits returns how long Step Functions waits before each new try after an error
// with this name. Only the first rule that matches counts.
func (s state) waits(t *testing.T, errorName string) []time.Duration {
	t.Helper()
	for _, rule := range s.Retry {
		if !slices.Contains(rule.ErrorEquals, errorName) && !slices.Contains(rule.ErrorEquals, "States.ALL") {
			continue
		}
		if rule.MaxAttempts == nil {
			t.Fatal("a rule without MaxAttempts tries three times, so write the number down")
		}
		var waits []time.Duration
		// Without these two, Step Functions waits one second, and then twice as long.
		wait := time.Duration(cmp.Or(rule.IntervalSeconds, 1)) * time.Second
		for range *rule.MaxAttempts {
			waits = append(waits, wait)
			wait = time.Duration(float64(wait) * cmp.Or(rule.BackoffRate, 2))
		}
		return waits
	}
	return nil
}

// covers: spec 0010 AC-18. The words come first, so a problem with the kanji can't
// stop them.
func TestWorkflow_LoadsTheWordsAndThenTheKanji(t *testing.T) {
	w := readWorkflow(t)
	var order []string
	for name := w.StartAt; name != "" && len(order) <= len(w.States); name = w.States[name].Next {
		order = append(order, name)
	}
	if want := []string{"Download", "Load", "DownloadKanji", "LoadKanji"}; !slices.Equal(order, want) || !w.States["LoadKanji"].End {
		t.Errorf("the steps are %v, want %v", order, want)
	}
}

// covers: spec 0010 AC-18. The last step replies with both loads. The reply about the
// words gets there only through a variable that both steps name.
func TestWorkflow_RepliesWithBothLoads(t *testing.T) {
	states := readWorkflow(t).States
	const reply = "{% $states.result.Payload %}"

	if got := states["Load"].Assign["words"]; got != reply {
		t.Errorf("Load keeps %q as words, want its reply %q", got, reply)
	}
	want := map[string]string{"words": "{% $words %}", "kanji": reply}
	if got := states["LoadKanji"].Output; !maps.Equal(got, want) {
		t.Errorf("LoadKanji replies with %v, want %v", got, want)
	}
}

// covers: spec 0009 AC-4, spec 0010 AC-18
func TestWorkflow_TriesAgain(t *testing.T) {
	states := readWorkflow(t).States
	threeTimes := []time.Duration{10 * time.Minute, 20 * time.Minute, 40 * time.Minute}

	for _, tt := range []struct {
		name, state, errorName string
		want                   []time.Duration
	}{
		{"a failed download", "Download", "wrapError", threeTimes},
		{"a failed load", "Load", "errorString", threeTimes},
		{"a failed download of the kanji", "DownloadKanji", "wrapError", threeTimes},
		{"a failed load of the kanji", "LoadKanji", "errorString", threeTimes},
		{"a refused kanji file", "LoadKanji", reflect.TypeFor[LoadRefused]().Name(), nil},
		{"a step that takes too long", "Load", "States.Timeout", threeTimes},
		// The name of the Go type, because Lambda reports that one.
		{"a refused file", "Load", reflect.TypeFor[LoadRefused]().Name(), nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			step, ok := states[tt.state]
			if !ok {
				t.Fatalf("the workflow has no state %q", tt.state)
			}
			if got := step.waits(t, tt.errorName); !slices.Equal(got, tt.want) {
				t.Errorf("waits before each new try = %v, want %v", got, tt.want)
			}
		})
	}
}

// covers: spec 0009 AC-4, AC-9. Otherwise the whole run could end before the last
// try, and the email would say that it ran out of time instead of why it failed.
func TestWorkflow_HasTimeForEveryTry(t *testing.T) {
	w := readWorkflow(t)
	var longest time.Duration
	for name, step := range w.States {
		if step.TimeoutSeconds == 0 {
			t.Errorf("the state %q has no TimeoutSeconds", name)
		}
		waits := step.waits(t, "States.Timeout")
		longest += time.Duration(step.TimeoutSeconds*(len(waits)+1)) * time.Second
		for _, wait := range waits {
			longest += wait
		}
	}

	if limit := time.Duration(w.TimeoutSeconds) * time.Second; longest == 0 || longest > limit {
		t.Errorf("all tries can take %v, and the workflow stops after %v", longest, limit)
	}
}

// covers: spec 0009 AC-1, AC-5, spec 0010 AC-18
func TestWorkflow_SendsEventsThatLoad(t *testing.T) {
	for step, want := range map[string]string{"Load": "words updates/a.gz", "LoadKanji": "kanji updates/a.gz"} {
		t.Run(step, func(t *testing.T) {
			payload := readWorkflow(t).States[step].Arguments.Payload
			if payload["file"] != "{% $states.input.file %}" {
				t.Fatalf("file = %q, want the one from the step before", payload["file"])
			}
			payload["file"] = "updates/a.gz" // as Step Functions fills it in

			var got string
			record := func(dictionary, file string, options services.LoadOptions) {
				if options != (services.LoadOptions{SkipUnchanged: true}) {
					t.Errorf("options = %+v, want every check on", options)
				}
				got = dictionary + " " + file
			}
			h := handler{
				mode: modeDictionary,
				loadDictionary: func(_ context.Context, file string, options services.LoadOptions) (*services.LoadResult, error) {
					record("words", file, options)
					return loaded(), nil
				},
				loadKanji: func(_ context.Context, file string, options services.LoadOptions) (*services.KanjiLoadResult, error) {
					record("kanji", file, options)
					return loadedKanji(), nil
				},
				countCardsWithoutEntry: func(context.Context) (int, error) { return 0, nil },
			}
			if _, err := h.handle(context.Background(), toEvent(t, payload)); err != nil {
				t.Fatal(err)
			}
			if got != want {
				t.Errorf("loaded %q, want %q", got, want)
			}
		})
	}
}

// covers: spec 0009 AC-10. From the event of the daily schedule to the number that
// the alarm reads.
func TestAgeCheck_ReachesTheAlarm(t *testing.T) {
	action := submatch(t, "dictionary_update.tf", `input\s*=\s*jsonencode\(\{\s*action\s*=\s*"(\w+)"\s*\}\)`)
	filter := submatch(t, "alerts.tf", `pattern\s*=\s*"\{ \$\.(\w+) = \* \}"`)
	value := submatch(t, "alerts.tf", `value\s*=\s*"\$\.(\w+)"`)

	var log bytes.Buffer
	h := handler{
		mode: modeDictionary,
		dictionaryAge: func(context.Context) (*services.Age, error) {
			return &services.Age{SourceDate: loaded().SourceDate, Days: 22}, nil
		},
		log: &log,
	}
	if _, err := h.handle(context.Background(), toEvent(t, map[string]string{"action": action})); err != nil {
		t.Fatal(err)
	}

	var line map[string]int
	if err := json.Unmarshal(log.Bytes(), &line); err != nil {
		t.Fatalf("log = %q: %v", log.String(), err)
	}
	if line[filter] != 22 || line[value] != 22 {
		t.Errorf("log = %q, and the alarm reads %q and %q", log.String(), filter, value)
	}
}

func toEvent(t *testing.T, payload map[string]string) event {
	t.Helper()
	content, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	var e event
	if err := json.Unmarshal(content, &e); err != nil {
		t.Fatal(err)
	}
	return e
}

// submatch returns the part in brackets of the only match in a production file. A
// match starts its line, so a line that is commented out doesn't count.
func submatch(t *testing.T, name, pattern string) string {
	t.Helper()
	found := regexp.MustCompile(`(?m)^[ \t]*`+pattern).FindAllSubmatch(readProduction(t, name), -1)
	if len(found) != 1 {
		t.Fatalf("%s has %d matches for %s, want 1", name, len(found), pattern)
	}
	return string(found[0][1])
}

// settings returns the environment that functions.tf gives one of the functions of
// this command. A value that isn't a plain string stays as Terraform code.
func settings(t *testing.T, function string) map[string]string {
	t.Helper()
	block := submatch(t, "functions.tf", function+`\s*=\s*\{[^{}]*environment\s*=\s*\{([^{}]*)\}`)
	found := map[string]string{}
	for _, line := range regexp.MustCompile(`(?m)^[ \t]*(\w+)\s*=\s*(.+)$`).FindAllStringSubmatch(block, -1) {
		found[line[1]] = strings.Trim(line[2], "\" \r")
	}
	return found
}

// covers: spec 0009 AC-11. Without its setting a function would start as "migrate",
// and an empty event would apply migrations.
func TestSettings_MatchTheFunctions(t *testing.T) {
	for _, tt := range []struct {
		function string
		mode     mode
		bucket   bool
	}{
		{"migrate", modeMigrate, false},
		{"operator", modeOperator, true},
		{"dictionary", modeDictionary, true},
	} {
		t.Run(tt.function, func(t *testing.T) {
			got := settings(t, tt.function)
			if mode, err := readMode(got[operatorActionsSetting], got[dictionaryActionsSetting]); mode != tt.mode || err != nil {
				t.Errorf("mode = %v, %v, want %v, from %v", mode, err, tt.mode, got)
			}
			if (got[bucketSetting] != "") != tt.bucket {
				t.Errorf("has %s = %v, want %v, from %v", bucketSetting, !tt.bucket, tt.bucket, got)
			}
		})
	}
}
