package ir

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanReviewNameFlags(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REVIEW_NAME_FLAGS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	fields := []struct {
		get func(*Name) bool
		set func(*Name, bool)
	}{
		{(*Name).AutoTemp, (*Name).SetAutoTemp},
		{(*Name).Used, (*Name).SetUsed},
		{(*Name).IsClosureVar, (*Name).SetIsClosureVar},
		{(*Name).Addrtaken, (*Name).SetAddrtaken},
		{(*Name).InlFormal, (*Name).SetInlFormal},
		{(*Name).InlLocal, (*Name).SetInlLocal},
		{(*Name).CoverageAuxVar, (*Name).SetCoverageAuxVar},
		{(*Name).NonMergeable, (*Name).SetNonMergeable},
	}
	rows := bufio.NewScanner(f)
	count := 0
	for rows.Scan() {
		var flags, replacement uint16
		var want string
		if _, err := fmt.Sscan(rows.Text(), &flags, &replacement, &want); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, field := range fields {
			instance := Name{flags: bitset16(flags), Offset_: 151}
			instance.op = ONAME
			old := 0
			if field.get(&instance) {
				old = 1
			}
			if instance.flags != bitset16(flags) || instance.op != ONAME || instance.Offset_ != 151 {
				t.Fatalf("getter changed metadata for %#x", flags)
			}
			field.set(&instance, replacement != 0)
			if instance.op != ONAME || instance.Offset_ != 151 {
				t.Fatalf("setter changed unrelated metadata for %#x", flags)
			}
			got = append(got, fmt.Sprintf("%d:%d", old, instance.flags))
		}
		if actual := strings.Join(got, ","); actual != want {
			t.Fatalf("word %#x -> %d: got %q, want %q", flags, replacement, actual, want)
		}
		count++
	}
	if err := rows.Err(); err != nil || count != 4 {
		t.Fatalf("read %d fixtures, error %v", count, err)
	}
}
