package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
)

func main() {
	pin, err := os.ReadFile(".go-version")
	if err != nil {
		log.Fatal(err)
	}
	want := "go" + strings.TrimSpace(string(pin))
	info, ok := debug.ReadBuildInfo()
	if !ok || info.GoVersion != want || runtime.Version() != want {
		log.Fatalf("running release does not match pin %q and executable metadata", want)
	}

	var environmentFailures int
	for _, root := range []string{"", "/golean/independent-version-control", want + "/toolchain"} {
		if err := os.Setenv("GOROOT", root); err != nil {
			log.Fatal(err)
		}
		if got := runtime.Version(); got != want {
			log.Fatalf("GOROOT=%q: runtime.Version()=%q, want %q", root, got, want)
		}
		if os.Getenv("GOROOT") != want {
			environmentFailures++
		}
	}
	if environmentFailures != 3 {
		log.Fatalf("environment-based mutant failed %d cases, want 3", environmentFailures)
	}
	fmt.Println("Runtime version matched the pinned executable release in three environment states. Reading the live environment failed all three.")
}
