package diag

import (
	"errors"
	"fmt"
	"testing"
)

func TestExitCodeTriad(t *testing.T) {
	t.Parallel()

	if got := ExitCode(nil); got != ExitOK {
		t.Fatalf("ExitCode(nil) = %d, want %d", got, ExitOK)
	}

	cErr := Contract("err_invalid_arg", "bad flag")
	if got := ExitCode(cErr); got != ExitContract {
		t.Fatalf("ExitCode(contract) = %d, want %d", got, ExitContract)
	}

	wrappedContract := fmt.Errorf("wrapped: %w", cErr)
	if got := ExitCode(wrappedContract); got != ExitContract {
		t.Fatalf("ExitCode(wrapped contract) = %d, want %d", got, ExitContract)
	}

	rErr := Runtime("err_io", "disk error")
	if got := ExitCode(rErr); got != ExitRuntime {
		t.Fatalf("ExitCode(runtime) = %d, want %d", got, ExitRuntime)
	}

	if got := ExitCode(errors.New("plain error")); got != ExitRuntime {
		t.Fatalf("ExitCode(plain) = %d, want %d", got, ExitRuntime)
	}
}
