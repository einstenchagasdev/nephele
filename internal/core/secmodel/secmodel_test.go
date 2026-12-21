package secmodel

import (
	"strings"
	"testing"

	"github.com/einstenchagasdev/nephele/internal/core/diag"
)

func TestValidateTargetUser(t *testing.T) {
	t.Parallel()

	for _, validID := range []int{10, 11, 12, 999} {
		if err := ValidateTargetUser(validID); err != nil {
			t.Fatalf("ValidateTargetUser(%d) unexpected error: %v", validID, err)
		}
	}

	for _, forbiddenID := range []int{0, -1, -10} {
		err := ValidateTargetUser(forbiddenID)
		if err == nil {
			t.Fatalf("ValidateTargetUser(%d) = nil, want contract error", forbiddenID)
		}
		if got := diag.ExitCode(err); got != diag.ExitContract {
			t.Fatalf("ValidateTargetUser(%d) exit code = %d, want %d", forbiddenID, got, diag.ExitContract)
		}
	}
}

func TestValidatePackageName(t *testing.T) {
	t.Parallel()

	valid := []string{
		"com.google.android.apps.bard",
		"com.google.android.googlequicksearchbox",
		"com.android.vending",
		"dev.nephele.dpc_v1",
	}
	for _, pkg := range valid {
		if err := ValidatePackageName(pkg); err != nil {
			t.Fatalf("ValidatePackageName(%q) unexpected error: %v", pkg, err)
		}
	}

	adversarial := []string{
		"",
		"bard",
		".com.example",
		"com.example.",
		"com..example",
		"-rf",
		"com.example;rm -rf /",
		"com.example$(id)",
		"com.example`id`",
		"com.example/../../etc/passwd",
		"com.123invalid.app",
		"com.example.app\nnewline",
		"com." + strings.Repeat("a", MaxPackageNameLen),
	}
	for _, pkg := range adversarial {
		err := ValidatePackageName(pkg)
		if err == nil {
			t.Fatalf("ValidatePackageName(%q) = nil, want contract error", pkg)
		}
		if got := diag.ExitCode(err); got != diag.ExitContract {
			t.Fatalf("ValidatePackageName(%q) exit code = %d, want %d", pkg, got, diag.ExitContract)
		}
	}
}
