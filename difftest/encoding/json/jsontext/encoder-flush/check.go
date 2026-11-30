package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Last                             uint64
	Profile, Depth, Offset, Capacity int
	Omit                             bool
	Data, Want                       string
}

func octets(s string) string {
	items := make([]string, len(s))
	for i, b := range []byte(s) {
		items[i] = strconv.Itoa(int(b))
	}
	return strings.Join(items, ",")
}

func run() error {
	const object = uint64(1) << 63
	var rows []fixture
	var wire bytes.Buffer
	for _, last := range []uint64{0, 1, object, object | 1, object | 2} {
		for _, data := range []string{"", "x", "null", `""`, "{}", "[]", "ab\xff"} {
			for depth := 1; depth <= 2; depth++ {
				if depth == 1 && last >= object {
					continue
				}
				for _, capacity := range []int{8, 32, 2048, 2049} {
					for _, offset := range []int{0, 14, 15, 16, 17, 63, 65, 4100} {
						for profile := range 5 {
							for omit := range 2 {
								pending, sent, end := data, "", offset
								failed, grew := false, false
								suppressed := last == 0 || last == object || last == object|1 ||
									last == object|2 && (data == "null" || data == `""` || data == "{}" || data == "[]")
								if profile != 0 && !suppressed {
									body := data
									if depth == 1 && omit == 0 {
										body += "\n"
									}
									n := len(body)
									switch profile {
									case 2:
										n = 0
										failed = true
									case 3:
										n = min(2, n)
										failed = true
									}
									sent, end = body[:n], offset+n
									if failed {
										pending = body[n:]
									} else {
										pending = ""
										grew = profile == 1 && capacity <= 2048 && end >= 2*capacity+2
									}
								}
								want := fmt.Sprintf("%d %t %t|%s|%s", end, failed, grew, octets(pending), octets(sent))
								rows = append(rows, fixture{last, profile, depth, offset, capacity, omit != 0, data, want})
								fmt.Fprint(&wire, profile, " ", last, " ", depth, " ", offset, " ", capacity, " ", omit)
								for _, b := range []byte(data) {
									fmt.Fprint(&wire, " ", b)
								}
								fmt.Fprintln(&wire)
							}
						}
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-encoder-flush", len(rows), &wire) {
		if got != rows[i].Want {
			return fmt.Errorf("fixture %+v: Lean %q", rows[i], got)
		}
	}
	f, err := os.CreateTemp("", "golean-encoder-flush-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_ENCODER_FLUSH", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanEncoderFlush", "difftest/encoding/json/jsontext/encoder-flush/testdata/flush_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
