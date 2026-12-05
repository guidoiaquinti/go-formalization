package pods

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanPodsWarningReview(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "stderr")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	stderr := os.Stderr
	os.Stderr = file
	defer func() { os.Stderr = stderr }()

	check := func(call func(string, ...any)) bool {
		if err := file.Truncate(0); err != nil {
			t.Fatal(err)
		}
		if _, err := file.Seek(0, 0); err != nil {
			t.Fatal(err)
		}
		call("%s:%02d\n", "\xff\nraw\n", 7)
		call("")
		got, err := os.ReadFile(file.Name())
		if err != nil {
			t.Fatal(err)
		}
		return string(got) == "warning: \xff\nraw\n:07\n\nwarning: \n"
	}
	if !check(warning) {
		t.Fatal("warning changed formatting or framing bytes")
	}
	if check(func(format string, args ...any) {
		fmt.Fprintln(os.Stderr, "warning: "+strings.TrimSpace(fmt.Sprintf(format, args...)))
	}) {
		t.Fatal("control accepted trimming formatted output")
	}
}
