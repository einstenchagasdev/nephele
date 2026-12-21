package main

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/einstenchagasdev/nephele/internal/core/diag"
)

func TestHelpParityAndJSON(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer
	if err := run([]string{"help", "--json"}, &stdout, &stderr); err != nil {
		t.Fatalf("help --json failed: %v", err)
	}
	var payload struct {
		OK       bool          `json:"ok"`
		Commands []commandSpec `json:"commands"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
		t.Fatalf("invalid help JSON: %v (raw=%q)", err, stdout.String())
	}
	if !payload.OK || len(payload.Commands) != len(registeredCommands) {
		t.Fatalf("unexpected help payload: %+v", payload)
	}
}

func TestVersionJSON(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer
	if err := run([]string{"version", "--json"}, &stdout, &stderr); err != nil {
		t.Fatalf("version --json failed: %v", err)
	}
	var payload struct {
		OK      bool   `json:"ok"`
		Version string `json:"version"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
		t.Fatalf("invalid version JSON: %v", err)
	}
	if !payload.OK || payload.Version == "" {
		t.Fatalf("unexpected version payload: %+v", payload)
	}
}

func TestVerifyTargetPositiveAndUser0Guard(t *testing.T) {
	t.Parallel()

	var stdout, stderr bytes.Buffer
	err := run([]string{"verify-target", "--user", "10", "--package", "com.google.android.apps.bard", "--json"}, &stdout, &stderr)
	if err != nil {
		t.Fatalf("verify-target valid failed: %v", err)
	}

	err = run([]string{"verify-target", "--user", "0", "--package", "com.google.android.apps.bard"}, &stdout, &stderr)
	if diag.ExitCode(err) != diag.ExitContract {
		t.Fatalf("verify-target user 0 exit code = %d, want %d (err=%v)", diag.ExitCode(err), diag.ExitContract, err)
	}

	err = run([]string{"verify-target", "--user", "10", "--package", "com.bad;rm -rf /"}, &stdout, &stderr)
	if diag.ExitCode(err) != diag.ExitContract {
		t.Fatalf("verify-target injection exit code = %d, want %d (err=%v)", diag.ExitCode(err), diag.ExitContract, err)
	}

	err = run([]string{"does-not-exist"}, &stdout, &stderr)
	if diag.ExitCode(err) != diag.ExitContract {
		t.Fatalf("unknown command exit code = %d, want %d (err=%v)", diag.ExitCode(err), diag.ExitContract, err)
	}
}
