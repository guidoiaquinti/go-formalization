package main

import (
	"log"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	fixtures := []struct{ input, want string }{
		{"0 0 0", "true/nil|false:nil:nil"},
		{"1 4 3 1 66 67 1", "true/3:66,67|true/3:66/2:67"},
		{"1 4 3 1 66 67 1 67", "false/4:1,66,67|true/3:66/2:67"},
		{"1 1 1 255", "true/1:255|panic"},
		{"1 1 1 254", "true/1:254|false:nil:nil"},
		{"1 3 1 0", "true/3:0|true/2:/2:"},
	}
	var input strings.Builder
	for _, fixture := range fixtures {
		input.WriteString(fixture.input + "\n")
	}
	for i, got := range check.LeanRows("godiff-rand-v2-chacha-framing", len(fixtures), strings.NewReader(input.String())) {
		if got != fixtures[i].want {
			log.Fatalf("Lean fixture %d got %q, want %q", i, got, fixtures[i].want)
		}
	}
	if err := check.TestInPackage("math/rand/v2", "TestGoLeanChaChaFramingControl",
		"difftest/math/rand/v2/chacha-framing/testdata/control_test.go"); err != nil {
		log.Fatal(err)
	}
}
