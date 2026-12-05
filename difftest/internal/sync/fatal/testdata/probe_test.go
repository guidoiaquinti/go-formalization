package sync_test

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"internal/sync"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestGoLeanInternalTermination(t *testing.T) {
	const env = "GOLEAN_INTERNAL_SYNC_TERMINATION_CASE"
	if wire, child := os.LookupEnv(env); child {
		mode, encoded, _ := strings.Cut(wire, "/")
		data, err := hex.DecodeString(encoded)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { fmt.Fprintln(os.Stderr, "unexpected deferred call") }()
		if mode == "throw" {
			sync.GoLeanThrow(string(data))
		} else {
			sync.GoLeanFatal(string(data))
		}
		t.Fatal("termination adapter returned")
	}
	for _, message := range []string{"", "sentinel", "two\nlines", "trailing\n", "\n\n", "tab\tand\rreturn", "λ☃", "\x00\xff"} {
		for _, mode := range []string{"fatal", "throw"} {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGoLeanInternalTermination$")
			cmd.Env = append(os.Environ(), env+"="+mode+"/"+hex.EncodeToString([]byte(message)), "GOTRACEBACK=none")
			output, err := cmd.CombinedOutput()
			cancel()
			want := "fatal error: " + strings.ReplaceAll(message, "\n", "\n\t") + "\n"
			actual := string(output)
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 2 {
				t.Fatalf("%s(%q): got %v and %q, want exit 2", mode, message, err, output)
			}
			if mode == "fatal" {
				if actual != want {
					t.Fatalf("fatal(%q): got %q, want %q", message, actual, want)
				}
			} else {
				stack, prefix := strings.CutPrefix(actual, want)
				if !prefix || !strings.Contains(stack, "runtime.throw(") || strings.Contains(stack, "unexpected deferred call") {
					t.Fatalf("throw(%q): got %q, want %q followed by runtime frames without defer execution", message, actual, want)
				}
			}
		}
	}
}
