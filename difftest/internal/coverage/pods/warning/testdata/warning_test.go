package pods

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanPodsWarning(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "stderr")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	stderr := os.Stderr
	os.Stderr = file
	defer func() { os.Stderr = stderr }()

	var expected []string
	observe := func(format string, args ...any) {
		expected = append(expected, fmt.Sprintf(format, args...))
		warning(format, args...)
	}
	observe("")
	observe("plain")
	observe("%s", "\x00\xff\n")
	observe("literal %%")
	observe("%v", []int{1, -2})
	observe("%q %04d", "é", -12)
	observe("%s", "")
	observe("%v", nil)
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for i := range 17000 {
			raw := make([]byte, random.Intn(32))
			random.Read(raw)
			switch i % 4 {
			case 0:
				observe("%s", raw)
			case 1:
				observe("%q: %#x", string(raw), random.Uint64())
			case 2:
				observe("%*d\n%t", random.Intn(32)-16, int32(random.Uint32()), i%3 == 0)
			case 3:
				observe("%% %s %v", raw, i)
			}
		}
	}

	if _, err := file.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	all, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	var rows bytes.Buffer
	for i, message := range expected {
		n := len(message) + len("warning: \n")
		if len(all) < n {
			t.Fatalf("profile %d: truncated stderr", i)
		}
		got := all[:n]
		if string(got) != "warning: "+message+"\n" {
			t.Fatalf("profile %d: stderr %q for formatted message %q", i, got, message)
		}
		all = all[n:]
		fmt.Fprint(&rows, len(message))
		for j := range len(message) {
			fmt.Fprintf(&rows, " %d", message[j])
		}
		fields := make([]string, len(got))
		for j, b := range got {
			fields[j] = strconv.Itoa(int(b))
		}
		fmt.Fprintf(&rows, "|%s\n", strings.Join(fields, ","))
	}
	if len(all) != 0 {
		t.Fatalf("unexpected trailing stderr: %q", all)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_PODS_WARNING_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
