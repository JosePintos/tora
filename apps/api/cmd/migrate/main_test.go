package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/ports"
	"github.com/JosePintos/tora/apps/api/internal/dictionary/application/services"
	"github.com/JosePintos/tora/apps/api/internal/platform/config"
	"github.com/JosePintos/tora/apps/api/internal/platform/dbadmin"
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

		{name: "status", operator: true, event: `{"action":"status"}`, want: `{"version":7,"dirty":true}`, wantCall: "status"},
		{name: "force", operator: true, event: `{"action":"force","version":6}`, want: `{"version":6}`, wantCall: "force"},
		{name: "force to nothing applied", operator: true, event: `{"action":"force","version":0}`, want: `{"version":0}`, wantCall: "force"},
		{name: "force without a version", operator: true, event: `{"action":"force"}`, wantErr: errVersionMissing},
		{name: "verify", operator: true, event: `{"action":"verify","host":"copy"}`, want: `{"rows":{"users":1}}`, wantCall: "verify copy"},
		{name: "create_user", operator: true, event: `{"action":"create_user","username":"jose","password":"secret"}`, want: `{"id":"id of jose/secret"}`},
		{name: "load_dictionary", operator: true, event: `{"action":"load_dictionary","file":"JMdict_e.gz"}`,
			want: `{"sourceDate":"2026-12-01","entries":3,"terms":5,"bytes":7,"seconds":1.5,"skipped":1}`, wantCall: "load JMdict_e.gz {AllowSmaller:false AllowOlder:false}"},
		{name: "load_dictionary allows smaller, and passes on a warning", operator: true, event: `{"action":"load_dictionary","file":"warn","allowSmaller":true}`,
			want: `{"sourceDate":"2026-12-01","entries":3,"terms":5,"bytes":7,"seconds":1.5,"skipped":1,"warning":"not cleaned up"}`, wantCall: "load warn {AllowSmaller:true AllowOlder:false}"},
		{name: "load_dictionary allows older, and reports a failure", operator: true, event: `{"action":"load_dictionary","file":"a","allowOlder":true}`,
			adminErr: errDatabase, wantErr: errDatabase, wantCall: "load a {AllowSmaller:false AllowOlder:true}"},
		{name: "load_dictionary without a file", operator: true, event: `{"action":"load_dictionary"}`, wantErr: errFileMissing},
		{name: "measure_dictionary", operator: true, event: `{"action":"measure_dictionary"}`,
			want: `{"searches":1000,"p50Ms":1.25,"p95Ms":20,"maxMs":90,"slowest":"し","bytes":7}`, wantCall: "measure"},
		{name: "measure_dictionary reports a failure", operator: true, event: `{"action":"measure_dictionary"}`, adminErr: errDatabase, wantErr: errDatabase, wantCall: "measure"},
		{name: "operator refuses to migrate", operator: true, event: `{}`, wantErr: errUnknownAction},
		{name: "operator reports a failure", operator: true, event: `{"action":"status"}`, adminErr: errDatabase, wantErr: errDatabase, wantCall: "status"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			admin := &mockAdmin{err: tt.adminErr}
			h := handler{
				admin:           admin,
				operatorActions: tt.operator,
				appPassword:     "app-password",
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
				measureDictionary: func(context.Context) (*services.Measurement, error) {
					admin.calls = append(admin.calls, "measure")
					return &services.Measurement{
						Searches: 1000, P50: 1250 * time.Microsecond, P95: 20 * time.Millisecond, Max: 90 * time.Millisecond,
						Slowest: "し", Bytes: 7,
					}, tt.adminErr
				},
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
