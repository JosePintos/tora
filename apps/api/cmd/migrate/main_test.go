package main

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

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

		{name: "status", operator: true, event: `{"action":"status"}`, want: `{"version":7,"dirty":true}`, wantCall: "status"},
		{name: "force", operator: true, event: `{"action":"force","version":6}`, want: `{"version":6}`, wantCall: "force"},
		{name: "force to nothing applied", operator: true, event: `{"action":"force","version":0}`, want: `{"version":0}`, wantCall: "force"},
		{name: "force without a version", operator: true, event: `{"action":"force"}`, wantErr: errVersionMissing},
		{name: "verify", operator: true, event: `{"action":"verify","host":"copy"}`, want: `{"rows":{"users":1}}`, wantCall: "verify copy"},
		{name: "create_user", operator: true, event: `{"action":"create_user","username":"jose","password":"secret"}`, want: `{"id":"id of jose/secret"}`},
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
