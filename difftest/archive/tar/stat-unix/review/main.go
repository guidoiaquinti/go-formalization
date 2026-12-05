package main

import (
	"fmt"
	"log"
	"runtime"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	fixture := "difftest/archive/tar/stat-unix/review/testdata/review_test.go"
	if err := check.TestInPackage("archive/tar", "TestGoLeanReviewStatUnix", fixture); err != nil {
		log.Fatal(err)
	}
	platform, raw, major, minor := 1, uint64(0xffffffff81234567), int64(129), int64(2311527)
	switch runtime.GOOS {
	case "linux":
		platform, raw, major, minor = 0, 0x9abcdeff12345678, 2596066390, 4025557880
	case "darwin":
	default:
		return
	}
	var input strings.Builder
	var wants []string
	for _, flag := range []int{48, 51, 52} {
		fmt.Fprintln(&input, platform, flag, 4000000001, 4000000002, raw, -5, 999999999, 44, 9, 3, 17)
		mj, mn := major, minor
		if flag == 48 {
			mj, mn = -(1 << 43), 1<<44
		}
		wants = append(wants, fmt.Sprintf("4000000001 4000000002 -5 999999999 3 17 %d %d %d", mj, mn, flag))
	}
	for i, got := range check.LeanRows("godiff-tar-stat-unix", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("stat profile %d got %q, want %q", i, got, wants[i])
		}
	}
}
