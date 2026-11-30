package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode                    int
	Prefix, Suffix          string
	Cached, Position, Issue int
	Kind                    byte
}

func normalized(b byte) byte {
	switch {
	case strings.IndexByte("nft\"{}[]", b) >= 0:
		return b
	case b == '-' || b >= '0' && b <= '9':
		return '0'
	default:
		return 0
	}
}

func delimiter(mode int, kind byte) byte {
	if mode == 4 {
		return ':'
	}
	if (mode == 2 || mode == 5) && kind != ']' && kind != '}' {
		return ','
	}
	return 0
}

func run() error {
	var rows []fixture
	var input bytes.Buffer
	add := func(mode int, prefix, suffix string, cached int) {
		r := fixture{Mode: mode, Prefix: prefix, Suffix: suffix, Cached: cached, Position: -1}
		rest := strings.TrimLeft(suffix, " \t\r\n")
		switch {
		case cached > 0:
			r.Kind, r.Position = normalized((prefix + suffix)[cached]), cached
		case rest == "":
			r.Issue = 2
			if mode == 0 {
				r.Issue = 1
			}
		default:
			var sep byte
			if rest[0] == ':' || rest[0] == ',' {
				sep = rest[0]
				rest = strings.TrimLeft(rest[1:], " \t\r\n")
			}
			if rest == "" {
				r.Issue = 2
				if delimiter(mode, '"') != sep {
					r.Issue = 3
				}
			} else if kind := normalized(rest[0]); delimiter(mode, kind) == sep {
				r.Kind, r.Position = kind, len(prefix)+len(suffix)-len(rest)
			} else {
				r.Issue = 3
			}
		}
		rows = append(rows, r)
		fmt.Fprint(&input, mode, " ", len(prefix), " ", cached)
		for _, b := range []byte(prefix + suffix) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}

	prefixes := []string{"", "[", "[0", "{", "{\"x\"", "{\"x\":0"}
	for mode, prefix := range prefixes {
		for _, lead := range []string{"", " \r\t\n", ",", " , \t", ":", " : \n"} {
			add(mode, prefix, lead, 0)
			for b := range 256 {
				add(mode, prefix, lead+string([]byte{byte(b)}), 0)
			}
		}
		for b := range 256 {
			add(mode, prefix, " "+string([]byte{byte(b)}), len(prefix)+1)
		}
		add(mode, prefix, " null", -1)
	}
	for i, got := range check.LeanRows("godiff-jsontext-peek-kind", len(rows), &input) {
		r := rows[i]
		outcome := fmt.Sprintf("%d %d %d", r.Kind, r.Position, r.Issue)
		if want := outcome + "|" + outcome; want != got {
			return fmt.Errorf("row %d %+v: Lean %q, want %q", i, r, got, want)
		}
	}
	f, err := os.CreateTemp("", "golean-peek-kind-*")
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
	if err := os.Setenv("GOLEAN_PEEK_KIND", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanPeekKind",
		"difftest/encoding/json/jsontext/peek-kind/testdata/peek_test.go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
