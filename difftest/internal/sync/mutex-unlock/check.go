package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	const dir = "difftest/internal/sync/mutex-unlock/testdata/"
	if err := check.TestInPackage("internal/sync", "TestGoLeanInternalMutexUnlock", dir+"export_test.go", dir+"probe_test.go"); err != nil {
		log.Fatal(err)
	}
	var input strings.Builder
	input.WriteString("0 0\n1 0\n1 2\n")
	expected := []string{"panic", "fatal | fatal", "fatal | fatal"}
	for waiters := 0; waiters <= 64; waiters++ {
		for _, flags := range []int{1, 3, 5} {
			if flags == 5 && waiters == 0 {
				continue
			}
			old := waiters*8 + flags
			want, permits := old-1, 0
			switch {
			case flags == 5:
				permits = 1
			case flags == 1 && waiters > 0:
				want, permits = (waiters-1)*8+2, 1
			}
			fmt.Fprintln(&input, 1, old)
			value := fmt.Sprintf("%d %d", want, permits)
			expected = append(expected, value+" | "+value)
		}
	}
	for i, got := range check.LeanRows("godiff-internal-sync-mutex-unlock", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("profile %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("%d internal Mutex.Unlock and %d direct unlockSlow profiles matched\n", len(expected), len(expected)-1)
}
