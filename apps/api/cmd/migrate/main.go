// Command migrate is the AWS Lambda function that applies database migrations.
//
// The same image runs as two functions. "migrate" only applies migrations, and
// the deploy workflow may call it. "operator" runs with OPERATOR_ACTIONS=true
// and offers the private commands instead: status, force, verify, create_user,
// load_dictionary, measure_dictionary.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/infrastructure/jmdict"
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

var (
	errOperatorOnly   = errors.New("this function only applies migrations: send an empty event, or call the operator function")
	errUnknownAction  = errors.New("action must be one of: status, force, verify, create_user, load_dictionary, measure_dictionary")
	errVersionMissing = errors.New("force needs a version")
	errFileMissing    = errors.New("load_dictionary needs a file: the name of a file in the dictionary bucket")
	errBucketMissing  = errors.New("DICTIONARY_BUCKET must be set to load a dictionary")
)

// event is the function's input. It can hold a password, so never log it.
type event struct {
	Action   string `json:"action"`
	Version  *int   `json:"version"`  // force
	Host     string `json:"host"`     // verify, optional
	Username string `json:"username"` // create_user
	Password string `json:"password"` // create_user

	// load_dictionary. The two checks stay on unless you switch them off.
	File         string `json:"file"`
	AllowSmaller bool   `json:"allowSmaller"`
	AllowOlder   bool   `json:"allowOlder"`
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
	Warning    string  `json:"warning,omitempty"`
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
	admin             admin
	operatorActions   bool
	appPassword       string
	createUser        func(ctx context.Context, username, password string) (id string, err error)
	loadDictionary    func(ctx context.Context, file string, options services.LoadOptions) (*services.LoadResult, error)
	measureDictionary func(ctx context.Context) (*services.Measurement, error)
}

// handle runs one invocation. Lambda reports a returned error as a failed
// function, with its message in the reply, which is what stops a deploy.
func (h handler) handle(ctx context.Context, e event) (any, error) {
	if !h.operatorActions {
		if e.Action != "" {
			return nil, errOperatorOnly
		}
		status, err := h.admin.Migrate(ctx, h.appPassword)
		if err != nil {
			return nil, err
		}
		return versionResult{Version: status.Version}, nil
	}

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
		result := loadResult{
			SourceDate: loaded.SourceDate.Format(time.DateOnly),
			Entries:    loaded.Entries,
			Terms:      loaded.Terms,
			Bytes:      loaded.Bytes,
			Seconds:    loaded.Duration.Seconds(),
			Skipped:    loaded.Skipped,
		}
		if loaded.Warning != nil {
			result.Warning = loaded.Warning.Error()
		}
		return result, nil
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
		file, err := s3file.Open(ctx, bucket, name)
		if err != nil {
			return nil, err
		}
		defer func() { _ = file.Close() }()
		source, err := jmdict.New(file)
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
	cfg := config.Load()
	admin, err := dbadmin.New(cfg.Database.URL, migrations.FS)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	lambda.Start(handler{
		admin:             admin,
		operatorActions:   os.Getenv("OPERATOR_ACTIONS") == "true",
		appPassword:       os.Getenv("APP_DB_PASSWORD"),
		createUser:        createUser(cfg),
		loadDictionary:    loadDictionary(cfg, os.Getenv("DICTIONARY_BUCKET")),
		measureDictionary: measureDictionary(cfg),
	}.handle)
}
