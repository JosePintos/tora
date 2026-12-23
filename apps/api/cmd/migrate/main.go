// Command migrate is the AWS Lambda function that applies database migrations.
//
// The same image runs as two functions. "migrate" only applies migrations, and
// the deploy workflow may call it. "operator" runs with OPERATOR_ACTIONS=true
// and offers the private commands instead: status, force, verify, create_user.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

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
	errUnknownAction  = errors.New("action must be one of: status, force, verify, create_user")
	errVersionMissing = errors.New("force needs a version")
)

// event is the function's input. It can hold a password, so never log it.
type event struct {
	Action   string `json:"action"`
	Version  *int   `json:"version"`  // force
	Host     string `json:"host"`     // verify, optional
	Username string `json:"username"` // create_user
	Password string `json:"password"` // create_user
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

// admin is the part of dbadmin.Admin the handler uses.
type admin interface {
	Migrate(ctx context.Context, appPassword string) (dbadmin.Status, error)
	Status() (dbadmin.Status, error)
	Force(version int) (dbadmin.Status, error)
	Verify(ctx context.Context, host string) (map[string]int64, error)
}

type handler struct {
	admin           admin
	operatorActions bool
	appPassword     string
	createUser      func(ctx context.Context, username, password string) (id string, err error)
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
	default:
		return nil, errUnknownAction
	}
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

func main() {
	cfg := config.Load()
	admin, err := dbadmin.New(cfg.Database.URL, migrations.FS)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	lambda.Start(handler{
		admin:           admin,
		operatorActions: os.Getenv("OPERATOR_ACTIONS") == "true",
		appPassword:     os.Getenv("APP_DB_PASSWORD"),
		createUser:      createUser(cfg),
	}.handle)
}
