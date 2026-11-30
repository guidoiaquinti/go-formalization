package runtime_test

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

const childInput = "GOLEAN_INC_TAIL_FATAL_INPUT"

func TestGoLeanIncTail(t *testing.T) {
	if arg := os.Getenv(childInput); arg != "" {
		word, err := strconv.ParseUint(arg, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		runtime.GoLeanIncTail(word)
		t.Fatal("incTail returned from overflow")
	}

	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(os.Getenv("GOLEAN_INC_TAIL_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(file)
	passed, fatal := 0, 0
	for {
		var row struct {
			Word uint64
			Want string
		}
		err := dec.Decode(&row)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(row.Want, "fatal ") {
			var head, tail uint32
			if _, err := fmt.Sscanf(row.Want, "fatal %d %d", &head, &tail); err != nil {
				t.Fatal(err)
			}
			command := exec.Command(executable, "-test.run=^TestGoLeanIncTail$")
			command.Env = append(os.Environ(), childInput+"="+strconv.FormatUint(row.Word, 10), "GOTRACEBACK=none")
			output, err := command.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 2 {
				t.Fatalf("overflow %016x did not exit with runtime fatal status: %v, %q", row.Word, err, output)
			}
			diagnostic := fmt.Sprintf("runtime: head = %d, tail = %d\nfatal error: headTailIndex overflow\n", head, tail)
			if !strings.HasPrefix(string(output), diagnostic) {
				t.Fatalf("overflow %016x output %q, want prefix %q", row.Word, output, diagnostic)
			}
			fatal++
			continue
		}
		returned, stored := runtime.GoLeanIncTail(row.Word)
		if got := fmt.Sprintf("returned %d", returned); got != row.Want || returned != stored {
			t.Fatalf("input %016x: got %q, stored %016x, want %q", row.Word, got, stored, row.Want)
		}
		passed++
	}
	if passed == 0 || fatal == 0 {
		t.Fatalf("missing success or fatal cases (%d, %d)", passed, fatal)
	}
	t.Logf("incTail matched %d successful calls and %d fatal subprocesses", passed, fatal)
}
