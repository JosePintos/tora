// Command migrate is the AWS Lambda function that applies database migrations.
//
// It runs as three functions, and a setting tells them apart:
//
//   - "migrate" only applies migrations. The deploy workflow may call it.
//   - "operator", with OPERATOR_ACTIONS=true, offers the private commands: status,
//     force, verify, create_user, load_dictionary, load_kanji, measure_dictionary.
//   - "dictionary", with DICTIONARY_ACTIONS=true, offers what runs without the
//     owner: update_dictionary, update_kanji and check_dictionary_age.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/domain"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/jmdict"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/kanjidic"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/s3file"
	"github.com/JosePintos/tora/apps/api/internal/platform/bootstrap"
	"github.com/JosePintos/tora/apps/api/internal/platform/clock"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/JosePintos/tora/apps/api/internal/platform/database"
	"github.com/JosePintos/tora/apps/api/internal/platform/dbadmin"
	"github.com/JosePintos/tora/apps/api/internal/user/application/commands"
	"github.com/JosePintos/tora/apps/api/migrations"
	"github.com/aws/aws-lambda-go/lambda"
)

// Names of settings in infrastructure/production/functions.tf.
const (
	operatorActionsSetting   = "OPERATOR_ACTIONS"
	dictionaryActionsSetting = "DICTIONARY_ACTIONS"
	bucketSetting            = "DICTIONARY_BUCKET"
)

var (
	errOperatorOnly   = errors.New("this function only applies migrations: send an empty event, or call the operator function")
	errUnknownAction  = errors.New("action must be one of: status, force, verify, create_user, load_dictionary, load_kanji, measure_dictionary")
	errDictionaryOnly = errors.New("action must be one of: update_dictionary, update_kanji, check_dictionary_age. For anything else, call the operator function")
	errVersionMissing = errors.New("force needs a version")
	errFileMissing    = errors.New("this action needs a file: the name of a file in the dictionary bucket")
	errFileTooLarge   = fmt.Errorf("the file has more than %d MB", services.MaxFileBytes>>20)
	errBucketMissing  = errors.New(bucketSetting + " must be set to load a dictionary")
	errChecksStayOn   = errors.New("an update can't switch off a check: call load_dictionary or load_kanji on the operator function")
	errTwoModes       = errors.New("set " + operatorActionsSetting + " or " + dictionaryActionsSetting + ", not both")
)

// mode is what this function may do.
type mode int

const (
	modeMigrate mode = iota
	modeOperator
	modeDictionary
)

func readMode(operatorActions, dictionaryActions string) (mode, error) {
	switch {
	case operatorActions == "true" && dictionaryActions == "true":
		return 0, errTwoModes
	case operatorActions == "true":
		return modeOperator, nil
	case dictionaryActions == "true":
		return modeDictionary, nil
	default:
		return modeMigrate, nil
	}
}

// LoadRefused is the error for a file that breaks a rule, so the update workflow
// doesn't try the same file again. Step Functions only sees the name of the
// outermost type (infrastructure/production/dictionary_update.asl.json), so don't
// rename it, and don't wrap it.
type LoadRefused struct{ reason error }

func (e LoadRefused) Error() string { return e.reason.Error() }
func (e LoadRefused) Unwrap() error { return e.reason }

// refusals are the errors that depend only on the file and the data there is now.
var refusals = []error{
	domain.ErrTooSmall, domain.ErrOlder, domain.ErrNoEntries, domain.ErrNoReading,
	jmdict.ErrNotJMdict, jmdict.ErrNoDate, jmdict.ErrCutOff,
	kanjidic.ErrNotKanjidic, kanjidic.ErrNoDate, kanjidic.ErrCutOff,
}

// markRefused turns a refusal into LoadRefused. Trying again can help with any
// other error, also with ports.ErrLoadRunning.
func markRefused(err error) error {
	for _, refusal := range refusals {
		if errors.Is(err, refusal) {
			return LoadRefused{reason: err}
		}
	}
	return err
}

// event is the function's input. It can hold a password, so never log it.
type event struct {
	Action   string `json:"action"`
	Version  *int   `json:"version"`  // force
	Host     string `json:"host"`     // verify, optional
	Username string `json:"username"` // create_user
	Password string `json:"password"` // create_user

	// load_dictionary, load_kanji, update_dictionary and update_kanji.
	File string `json:"file"`
	// load_dictionary and load_kanji. The two checks stay on unless you switch them off.
	AllowSmaller bool `json:"allowSmaller"`
	AllowOlder   bool `json:"allowOlder"`
}

type versionResult struct {
	Version int `json:"version"`
}

type verifyResult struct {
	Rows map[string]int64 `json:"rows"`
}

type createUserResult struct {
	ID string `json:"id"`
}

type loadResult struct {
	SourceDate string  `json:"sourceDate"`
	Entries    int     `json:"entries"`
	Terms      int     `json:"terms"`
	Bytes      int64   `json:"bytes"`
	Seconds    float64 `json:"seconds"`
	Skipped    int     `json:"skipped"`
	// CardsWithoutEntry is nil only when the count failed: 0 is good news.
	CardsWithoutEntry *int   `json:"cardsWithoutEntry,omitempty"`
	Warning           string `json:"warning,omitempty"`
}

type updateResult struct {
	SourceDate string `json:"sourceDate"`
	Unchanged  bool   `json:"unchanged"`
	// Nil when nothing was loaded, which leaves out its fields. SourceDate is in
	// both, and Go writes the outer one.
	*loadResult
}

type kanjiResult struct {
	SourceDate string  `json:"sourceDate"`
	Kanji      int     `json:"kanji"`
	Seconds    float64 `json:"seconds"`
}

// updateKanjiResult works like updateResult.
type updateKanjiResult struct {
	SourceDate string `json:"sourceDate"`
	Unchanged  bool   `json:"unchanged"`
	*kanjiResult
}

type ageResult struct {
	SourceDate string `json:"sourceDate"`
	AgeDays    int    `json:"ageDays"`
}

type measureResult struct {
	Searches int     `json:"searches"`
	P50Ms    float64 `json:"p50Ms"`
	P95Ms    float64 `json:"p95Ms"`
	MaxMs    float64 `json:"maxMs"`
	Slowest  string  `json:"slowest"`
	Bytes    int64   `json:"bytes"`
}

// admin is the part of dbadmin.Admin the handler uses.
type admin interface {
	Migrate(ctx context.Context, appPassword string) (dbadmin.Status, error)
	Status() (dbadmin.Status, error)
	Force(version int) (dbadmin.Status, error)
	Verify(ctx context.Context, host string) (map[string]int64, error)
}

type handler struct {
	admin                  admin
	mode                   mode
	appPassword            string
	createUser             func(ctx context.Context, username, password string) (id string, err error)
	loadDictionary         func(ctx context.Context, file string, options services.LoadOptions) (*services.LoadResult, error)
	loadKanji              func(ctx context.Context, file string, options services.LoadOptions) (*services.KanjiLoadResult, error)
	countCardsWithoutEntry func(ctx context.Context) (int, error)
	measureDictionary      func(ctx context.Context) (*services.Measurement, error)
	dictionaryAge          func(ctx context.Context) (*services.Age, error)
	// log is where check_dictionary_age writes the line that becomes a metric.
	log io.Writer
}

// handle runs one invocation. Lambda reports a returned error as a failed
// function, with its message in the reply, which is what stops a deploy.
func (h handler) handle(ctx context.Context, e event) (any, error) {
	switch h.mode {
	case modeOperator:
		return h.handleOperator(ctx, e)
	case modeDictionary:
		return h.handleDictionary(ctx, e)
	}

	if e.Action != "" {
		return nil, errOperatorOnly
	}
	status, err := h.admin.Migrate(ctx, h.appPassword)
	if err != nil {
		return nil, err
	}
	return versionResult{Version: status.Version}, nil
}

func (h handler) handleOperator(ctx context.Context, e event) (any, error) {
	switch e.Action {
	case "status":
		status, err := h.admin.Status()
		if err != nil {
			return nil, err
		}
		return status, nil
	case "force":
		if e.Version == nil {
			return nil, errVersionMissing
		}
		status, err := h.admin.Force(*e.Version)
		if err != nil {
			return nil, err
		}
		return versionResult{Version: status.Version}, nil
	case "verify":
		rows, err := h.admin.Verify(ctx, e.Host)
		if err != nil {
			return nil, err
		}
		return verifyResult{Rows: rows}, nil
	case "create_user":
		id, err := h.createUser(ctx, e.Username, e.Password)
		if err != nil {
			return nil, err
		}
		return createUserResult{ID: id}, nil
	case "load_dictionary":
		if e.File == "" {
			return nil, errFileMissing
		}
		loaded, err := h.loadDictionary(ctx, e.File, services.LoadOptions{
			AllowSmaller: e.AllowSmaller,
			AllowOlder:   e.AllowOlder,
		})
		if err != nil {
			return nil, err
		}
		return h.reportLoad(ctx, loaded), nil
	case "load_kanji":
		if e.File == "" {
			return nil, errFileMissing
		}
		loaded, err := h.loadKanji(ctx, e.File, services.LoadOptions{
			AllowSmaller: e.AllowSmaller,
			AllowOlder:   e.AllowOlder,
		})
		if err != nil {
			return nil, err
		}
		return reportKanji(loaded), nil
	case "measure_dictionary":
		measured, err := h.measureDictionary(ctx)
		if err != nil {
			return nil, err
		}
		return measureResult{
			Searches: measured.Searches,
			P50Ms:    milliseconds(measured.P50),
			P95Ms:    milliseconds(measured.P95),
			MaxMs:    milliseconds(measured.Max),
			Slowest:  measured.Slowest,
			Bytes:    measured.Bytes,
		}, nil
	default:
		return nil, errUnknownAction
	}
}

// handleDictionary offers the actions that run without the owner. An empty
// event must end here with an error, and never apply migrations.
func (h handler) handleDictionary(ctx context.Context, e event) (any, error) {
	switch e.Action {
	case "update_dictionary":
		if e.AllowSmaller || e.AllowOlder {
			return nil, errChecksStayOn
		}
		if e.File == "" {
			return nil, errFileMissing
		}
		loaded, err := h.loadDictionary(ctx, e.File, services.LoadOptions{SkipUnchanged: true})
		if err != nil {
			return nil, markRefused(err)
		}
		result := updateResult{SourceDate: loaded.SourceDate.Format(time.DateOnly), Unchanged: loaded.Unchanged}
		if !loaded.Unchanged {
			result.loadResult = h.reportLoad(ctx, loaded)
		}
		return result, nil
	case "update_kanji":
		if e.AllowSmaller || e.AllowOlder {
			return nil, errChecksStayOn
		}
		if e.File == "" {
			return nil, errFileMissing
		}
		loaded, err := h.loadKanji(ctx, e.File, services.LoadOptions{SkipUnchanged: true})
		if err != nil {
			return nil, markRefused(err)
		}
		result := updateKanjiResult{SourceDate: loaded.SourceDate.Format(time.DateOnly), Unchanged: loaded.Unchanged}
		if !loaded.Unchanged {
			result.kanjiResult = reportKanji(loaded)
		}
		return result, nil
	case "check_dictionary_age":
		age, err := h.dictionaryAge(ctx)
		if err != nil {
			return nil, err
		}
		// Only this JSON on its line, because a log metric filter reads it
		// (infrastructure/production/alerts.tf). This function has no route to
		// CloudWatch to send the metric itself.
		if _, err := fmt.Fprintf(h.log, "{\"dictionaryAgeDays\":%d}\n", age.Days); err != nil {
			return nil, fmt.Errorf("write the age: %w", err)
		}
		return ageResult{SourceDate: age.SourceDate.Format(time.DateOnly), AgeDays: age.Days}, nil
	default:
		return nil, errDictionaryOnly
	}
}

// reportLoad describes a load that is saved, and counts the cards that lost their
// entry. From here on a problem is only a warning.
func (h handler) reportLoad(ctx context.Context, loaded *services.LoadResult) *loadResult {
	result := &loadResult{
		SourceDate: loaded.SourceDate.Format(time.DateOnly),
		Entries:    loaded.Entries,
		Terms:      loaded.Terms,
		Bytes:      loaded.Bytes,
		Seconds:    loaded.Duration.Seconds(),
		Skipped:    loaded.Skipped,
	}
	var warnings []string
	if loaded.Warning != nil {
		warnings = append(warnings, loaded.Warning.Error())
	}

	// If this function ran out of time now, the next try would only say that the
	// dictionary is unchanged, and the warning would be lost.
	if deadline, ok := ctx.Deadline(); ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, deadline.Add(-ports.TimeToReport))
		defer cancel()
	}
	if count, err := h.countCardsWithoutEntry(ctx); err != nil {
		warnings = append(warnings, fmt.Sprintf("the dictionary is loaded, but counting the cards without an entry failed: %v", err))
	} else {
		result.CardsWithoutEntry = &count
	}
	result.Warning = strings.Join(warnings, "; ")
	return result
}

func reportKanji(loaded *services.KanjiLoadResult) *kanjiResult {
	return &kanjiResult{
		SourceDate: loaded.SourceDate.Format(time.DateOnly),
		Kanji:      loaded.Kanji,
		Seconds:    loaded.Duration.Seconds(),
	}
}

func milliseconds(d time.Duration) float64 {
	return float64(d.Microseconds()) / 1000
}

// createUser adds an account through UserService.Create, so the username and
// password rules are the same as for public sign up.
func createUser(cfg *config.Config) func(context.Context, string, string) (string, error) {
	return func(ctx context.Context, username, password string) (string, error) {
		db, err := database.New(cfg)
		if err != nil {
			return "", fmt.Errorf("connect to the database: %w", err)
		}
		defer db.Close()

		user, err := bootstrap.New(db, cfg, clock.System{}).UserService.Create(ctx, commands.CreateUserCommand{
			Username: username,
			Password: password,
		})
		if err != nil {
			return "", err
		}
		return user.ID.String(), nil
	}
}

// loadDictionary replaces the dictionary with a file from the bucket. It connects
// s3file itself, although only bootstrap wires adapters elsewhere: the API uses
// bootstrap too, and would get the S3 library with it.
func loadDictionary(cfg *config.Config, bucket string) func(context.Context, string, services.LoadOptions) (*services.LoadResult, error) {
	return func(ctx context.Context, name string, options services.LoadOptions) (*services.LoadResult, error) {
		if bucket == "" {
			return nil, errBucketMissing
		}
		content, err := readFile(ctx, s3file.Bucket(bucket), name)
		if err != nil {
			return nil, err
		}
		source, err := jmdict.New(bytes.NewReader(content))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}

		db, err := database.New(cfg)
		if err != nil {
			return nil, fmt.Errorf("connect to the database: %w", err)
		}
		defer db.Close()

		return bootstrap.NewDictionaryLoader(db, clock.System{}).Load(ctx, source, options)
	}
}

// loadKanji does the same for the kanji dictionary.
func loadKanji(cfg *config.Config, bucket string) func(context.Context, string, services.LoadOptions) (*services.KanjiLoadResult, error) {
	return func(ctx context.Context, name string, options services.LoadOptions) (*services.KanjiLoadResult, error) {
		if bucket == "" {
			return nil, errBucketMissing
		}
		content, err := readFile(ctx, s3file.Bucket(bucket), name)
		if err != nil {
			return nil, err
		}
		source, err := kanjidic.New(bytes.NewReader(content))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}

		db, err := database.New(cfg)
		if err != nil {
			return nil, fmt.Errorf("connect to the database: %w", err)
		}
		defer db.Close()

		return bootstrap.NewKanjiLoader(db, clock.System{}).Load(ctx, source, options)
	}
}

// readFile reads the whole file before anything looks at it. Read piece by piece
// during the load, a dropped connection would look like a file that is cut off,
// which is never tried again.
func readFile(ctx context.Context, bucket s3file.Bucket, name string) ([]byte, error) {
	file, err := bucket.Open(ctx, name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	content, err := io.ReadAll(io.LimitReader(file, services.MaxFileBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read %s from the dictionary bucket: %w", name, err)
	}
	if len(content) > services.MaxFileBytes {
		return nil, fmt.Errorf("read %s: %w", name, errFileTooLarge)
	}
	return content, nil
}

// countCardsWithoutEntry asks the card context, so the dictionary context still
// knows nothing about cards.
func countCardsWithoutEntry(cfg *config.Config) func(context.Context) (int, error) {
	return func(ctx context.Context) (int, error) {
		db, err := database.New(cfg)
		if err != nil {
			return 0, fmt.Errorf("connect to the database: %w", err)
		}
		defer db.Close()

		return bootstrap.New(db, cfg, clock.System{}).CardService.CountCardsWithoutEntry(ctx)
	}
}

func dictionaryAge(cfg *config.Config) func(context.Context) (*services.Age, error) {
	return func(ctx context.Context) (*services.Age, error) {
		db, err := database.New(cfg)
		if err != nil {
			return nil, fmt.Errorf("connect to the database: %w", err)
		}
		defer db.Close()

		return bootstrap.NewDictionaryAge(db, clock.System{}).Age(ctx)
	}
}

// measureDictionary times searches from here, next to the database, so the
// internet isn't part of the result.
func measureDictionary(cfg *config.Config) func(context.Context) (*services.Measurement, error) {
	return func(ctx context.Context) (*services.Measurement, error) {
		db, err := database.New(cfg)
		if err != nil {
			return nil, fmt.Errorf("connect to the database: %w", err)
		}
		defer db.Close()

		return bootstrap.NewDictionaryMeter(db, clock.System{}).Measure(ctx)
	}
}

func main() {
	mode, err := readMode(os.Getenv(operatorActionsSetting), os.Getenv(dictionaryActionsSetting))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cfg := config.Load()
	admin, err := dbadmin.New(cfg.Database.URL, migrations.FS)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	lambda.Start(handler{
		admin:                  admin,
		mode:                   mode,
		appPassword:            os.Getenv("APP_DB_PASSWORD"),
		createUser:             createUser(cfg),
		loadDictionary:         loadDictionary(cfg, os.Getenv(bucketSetting)),
		loadKanji:              loadKanji(cfg, os.Getenv(bucketSetting)),
		countCardsWithoutEntry: countCardsWithoutEntry(cfg),
		measureDictionary:      measureDictionary(cfg),
		dictionaryAge:          dictionaryAge(cfg),
		log:                    os.Stdout,
	}.handle)
}
