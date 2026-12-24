// Package deploy tests the scripts in .github/scripts that decide whether a
// deploy continues. It runs the real scripts with fake aws, curl and sleep
// commands, so nothing leaves this machine and no test waits.
//
// Go doesn't notice changes to files outside the module, so after editing a
// script run these with -count=1, as CI does.
package deploy

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

const (
	throttled = "An error occurred (TooManyRequestsException) when calling the Invoke operation: Rate Exceeded."

	page         = `<!doctype html><html><body><div id="root"></div></body></html>`
	refusedLogin = `{"errors":[{"message":"invalid username or password","extensions":{"code":"UNAUTHENTICATED"}}],"data":null}`
	// .test never exists, so even a broken fake could not reach a real site.
	siteHost = "tora.test"
)

// invocation is how the fake AWS CLI answers one call to the migrate function.
type invocation struct {
	reply         string // what the function returned
	functionError string // "None" when the function worked
	cliError      string // when set, the command itself fails with this message
}

// covers: AC-7. A failed migration must stop the deploy, although the AWS CLI
// exits with success when the function it called has failed.
func TestRunMigrations(t *testing.T) {
	worked := invocation{reply: `{"version":8}`, functionError: "None"}
	busy := invocation{cliError: throttled}

	for _, tt := range []struct {
		name        string
		invocations []invocation
		wantOK      bool
		wantCalls   int
		wantOutput  string
	}{
		{
			name:        "continues when the function reports a version",
			invocations: []invocation{worked},
			wantOK:      true,
			wantCalls:   1,
			wantOutput:  `migrate replied: {"version":8}`,
		},
		{
			name:        "stops when the function fails",
			invocations: []invocation{{reply: `{"errorMessage":"migration 9 failed"}`, functionError: "Unhandled"}},
			wantCalls:   1,
			wantOutput:  "migration 9 failed",
		},
		{
			name:        "stops when a failure also mentions a version",
			invocations: []invocation{{reply: `{"errorMessage":"dirty","version":9}`, functionError: "Unhandled"}},
			wantCalls:   1,
			wantOutput:  "The migrations failed",
		},
		{
			name:        "stops when the reply has no version",
			invocations: []invocation{{reply: `null`, functionError: "None"}},
			wantCalls:   1,
			wantOutput:  "The migrations failed",
		},
		{
			// The first call may still be running, so a second one is not safe.
			name:        "never repeats a call that may have started",
			invocations: []invocation{{cliError: "Read timeout on endpoint URL"}, worked},
			wantCalls:   1,
			wantOutput:  "Could not run the migrations",
		},
		{
			name:        "tries again when AWS throttles",
			invocations: []invocation{busy, busy, worked},
			wantOK:      true,
			wantCalls:   3,
			wantOutput:  `migrate replied: {"version":8}`,
		},
		{
			name:        "stops when AWS keeps throttling",
			invocations: []invocation{busy, busy, busy, busy, busy, worked},
			wantCalls:   5,
			wantOutput:  "AWS kept throttling",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakes(t)
			for i, call := range tt.invocations {
				prefix := fmt.Sprintf("aws.%d.", i+1)
				if call.cliError != "" {
					f.write(prefix+"fail", call.cliError)
					continue
				}
				f.write(prefix+"reply", call.reply)
				f.write(prefix+"function-error", call.functionError)
			}

			output, ok := f.run("run-migrations.sh", "MIGRATE_FUNCTION=migrate-under-test")

			if ok != tt.wantOK {
				t.Errorf("succeeded = %v, want %v", ok, tt.wantOK)
			}
			if !strings.Contains(output, tt.wantOutput) {
				t.Errorf("output does not contain %q", tt.wantOutput)
			}
			calls := f.calls("aws")
			if len(calls) != tt.wantCalls {
				t.Fatalf("AWS was called %d times, want %d", len(calls), tt.wantCalls)
			}
			for _, call := range calls {
				// Without this the AWS CLI repeats a call that timed out.
				if !strings.HasPrefix(call, "attempts=1 ") {
					t.Errorf("the AWS CLI may retry by itself: %s", call)
				}
				if !strings.Contains(call, "lambda invoke --function-name migrate-under-test ") {
					t.Errorf("called something else than migrate: %s", call)
				}
			}
		})
	}
}

// visit is what the site answers during one attempt of the check. An empty
// value means that the request fails.
type visit struct{ page, decks, login string }

// covers: AC-8, and AC-2 of spec 0002. The workflow goes back to the previous version when this check
// fails, so it must fail for a broken site and pass for a slow one.
func TestCheckSite(t *testing.T) {
	healthy := visit{page: page, decks: page, login: refusedLogin}

	for _, tt := range []struct {
		name         string
		visits       []visit
		wantOK       bool
		wantAttempts int
	}{
		{"passes when the pages load and an unknown user is refused", []visit{healthy}, true, 1},
		{"passes when only the third attempt works", []visit{{}, {page: page}, healthy}, true, 3},
		{"fails when nothing answers", []visit{{}, {}, {}}, false, 3},
		{"fails when / returns something else", repeat(visit{page: "<h1>Example Domain</h1>", decks: page, login: refusedLogin}), false, 3},
		{"fails when the page doesn't load", repeat(visit{decks: page, login: refusedLogin}), false, 3},
		{"fails when a page address doesn't load", repeat(visit{page: page, login: refusedLogin}), false, 3},
		{"fails when a page address returns something else", repeat(visit{page: page, decks: "<Code>AccessDenied</Code>", login: refusedLogin}), false, 3},
		{"fails when the API can't reach the database", repeat(visit{page: page, decks: page, login: `{"errors":[{"extensions":{"code":"INTERNAL_SERVER_ERROR"}}],"data":null}`}), false, 3},
		{"fails when the origin secret is wrong", repeat(visit{page: page, decks: page, login: "forbidden"}), false, 3},
		{"fails when a made up user can sign in", repeat(visit{page: page, decks: page, login: `{"data":{"login":{"token":"t"}}}`}), false, 3},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakes(t)
			for i, v := range tt.visits {
				for j, reply := range []string{v.page, v.decks, v.login} {
					if reply != "" {
						f.write(fmt.Sprintf("curl.%d.reply", 3*i+j+1), reply)
					}
				}
			}

			output, ok := f.run("check-site.sh", "SITE_URL=https://"+siteHost)

			if ok != tt.wantOK {
				t.Errorf("succeeded = %v, want %v", ok, tt.wantOK)
			}
			calls := f.calls("curl")
			if len(calls) != 3*tt.wantAttempts {
				t.Fatalf("made %d requests, want %d", len(calls), 3*tt.wantAttempts)
			}

			// covers: AC-9. The log is public, so GitHub must learn to hide the
			// address before anything else is printed.
			if first, _, _ := strings.Cut(output, "\n"); first != "::add-mask::"+siteHost {
				t.Errorf("first line = %q, want the mask", first)
			}

			// A repeated name would run into the login limit after 10 deploys.
			logins := map[string]bool{}
			for i, call := range calls {
				if i%3 != 2 {
					want := []string{"/", "/decks"}[i%3]
					if !strings.HasSuffix(call, " https://"+siteHost+want) {
						t.Errorf("request %d is not for %s: %s", i+1, want, call)
					}
					continue
				}
				if !strings.Contains(call, "https://"+siteHost+"/query ") {
					t.Errorf("request %d is not for the API: %s", i+1, call)
				}
				logins[call] = true
			}
			if len(logins) != tt.wantAttempts {
				t.Errorf("%d different logins in %d attempts, want a new username each time", len(logins), tt.wantAttempts)
			}
		})
	}
}

// repeat is a site that answers the same on all three attempts.
func repeat(v visit) []visit { return []visit{v, v, v} }

// --- Fake commands ---

// Each fake counts its calls, writes down its arguments, and answers from the
// file with that number. Without a file the call fails.
const (
	fakeAWS = `#!/usr/bin/env bash
echo "attempts=$AWS_MAX_ATTEMPTS $*" >>"$FAKES/aws.calls"
n=$(wc -l <"$FAKES/aws.calls"); n=$((n))
if [[ ! -f $FAKES/aws.$n.reply ]]; then
  cat "$FAKES/aws.$n.fail" >&2
  exit 254
fi
cat "$FAKES/aws.$n.reply" >"${@: -1}"
cat "$FAKES/aws.$n.function-error"
`
	fakeCurl = `#!/usr/bin/env bash
echo "$*" >>"$FAKES/curl.calls"
n=$(wc -l <"$FAKES/curl.calls"); n=$((n))
if [[ ! -f $FAKES/curl.$n.reply ]]; then
  echo "curl: (28) Operation timed out" >&2
  exit 28
fi
cat "$FAKES/curl.$n.reply"
`
	fakeSleep = `#!/usr/bin/env bash
`
)

type fakes struct {
	t   *testing.T
	dir string
}

func newFakes(t *testing.T) fakes {
	t.Helper()
	f := fakes{t: t, dir: t.TempDir()}
	for name, script := range map[string]string{"aws": fakeAWS, "curl": fakeCurl, "sleep": fakeSleep} {
		f.write(name, script)
		//nolint:gosec // G302: the scripts under test must be able to run it
		if err := os.Chmod(filepath.Join(f.dir, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func (f fakes) write(name, content string) {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(f.dir, name), []byte(content), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

// calls returns the arguments of every call to a fake command, in order.
func (f fakes) calls(name string) []string {
	f.t.Helper()
	//nolint:gosec // G304: reads a file that the fakes wrote in the test's own folder
	content, err := os.ReadFile(filepath.Join(f.dir, name+".calls"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		f.t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(content)), "\n")
}

// run runs a script from .github/scripts and reports whether it succeeded.
func (f fakes) run(script string, env ...string) (output string, ok bool) {
	f.t.Helper()
	path, err := filepath.Abs(filepath.Join("..", "..", "..", "..", ".github", "scripts", script))
	if err != nil {
		f.t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		f.t.Fatal(err)
	}

	// Bash itself puts the fakes first in PATH, because on Windows only Bash
	// knows how to write that folder in its own PATH.
	//nolint:gosec // G204: runs a script from this repository, chosen by the test
	cmd := exec.Command(findBash(f.t), "-c", `PATH="$PWD:$PATH" exec bash "$0"`, filepath.ToSlash(path))
	cmd.Dir = f.dir
	cmd.Env = append(os.Environ(), append(env, "FAKES="+filepath.ToSlash(f.dir))...)
	combined, err := cmd.CombinedOutput()

	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		f.t.Fatal(err)
	}
	f.t.Logf("%s, exit code %s:\n%s", script, strconv.Itoa(cmd.ProcessState.ExitCode()), combined)
	return string(combined), err == nil
}

// findBash returns the Bash to use. On Windows it is the one that comes with
// Git: plain "bash" is often WSL, which can't run these.
func findBash(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "windows" {
		bash, err := exec.LookPath("bash")
		if err != nil {
			t.Fatal(err)
		}
		return bash
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("needs Git Bash")
	}
	for dir := filepath.Dir(git); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		bash := filepath.Join(dir, "bin", "bash.exe")
		if _, err := os.Stat(bash); err == nil {
			return bash
		}
	}
	t.Skip("needs Git Bash")
	return ""
}
