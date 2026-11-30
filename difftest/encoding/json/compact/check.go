package main

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func render(status, result string) string {
	bs := []byte(result)
	fields := make([]string, len(bs))
	for i, b := range bs {
		fields[i] = strconv.Itoa(int(b))
	}
	return status + " " + strings.Join(fields, ",")
}

func main() {
	var wire bytes.Buffer
	var want []string
	add := func(source, result string, valid bool, reserve bool) {
		dst := bytes.NewBufferString("P:")
		if reserve {
			dst.Grow(len(source) + 10)
		}
		err := json.Compact(dst, []byte(source))
		formatted, formatErr := jsontext.AppendFormat(nil, []byte(source),
			json.ReportErrorsWithLegacySemantics(true), jsontext.AllowDuplicateNames(true),
			jsontext.AllowInvalidUTF8(true), jsontext.PreserveRawStrings(true))
		if valid {
			if err != nil || formatErr != nil || string(formatted) != result || dst.String() != "P:"+result {
				log.Fatalf("source %q: Compact %q, %v, formatter %q, %v, want %q",
					source, dst.String(), err, formatted, formatErr, result)
			}
			fmt.Fprint(&wire, 1)
			for _, b := range formatted {
				fmt.Fprint(&wire, " ", b)
			}
			want = append(want, render("ok", "P:"+result))
		} else {
			var syntax *json.SyntaxError
			if !errors.As(err, &syntax) || formatErr == nil || dst.String() != "P:" {
				log.Fatalf("source %q: Compact %q, %v, formatter error %v, want preserved prefix and syntax error",
					source, dst.String(), err, formatErr)
			}
			fmt.Fprint(&wire, 0)
			want = append(want, render("error", "P:"))
		}
		fmt.Fprintln(&wire)
	}
	add(" \n [ \"a b\" , 1e+02 ] \t", `["a b",1e+02]`, true, false)
	add(" \"\xff\" ", "\"\xff\"", true, true)
	add(`{ "k" : "\u0061", "\u006b" : "\/" }`, `{"k":"\u0061","\u006b":"\/"}`, true, true)
	add("", "", false, false)
	add("[1, 2] null", "", false, true)
	add(`["first",{"long": }`, "", false, false)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 20_000 {
			a := strconv.FormatInt(int64(rng.Uint64()), 10)
			b := strconv.Quote("item " + strconv.Itoa(rng.Intn(1000)))
			ws := []string{"", " ", "\r\n", "\t"}[rng.Intn(4)]
			mode := rng.Intn(5)
			reserve := rng.Intn(2) == 0
			switch mode {
			case 0:
				add(ws+"["+ws+a+ws+","+ws+b+ws+"]"+ws, "["+a+","+b+"]", true, reserve)
			case 1:
				add(ws+"{\"k\""+ws+":"+a+","+ws+"\"\\u006b\":"+ws+b+"}"+ws,
					"{\"k\":"+a+",\"\\u006b\":"+b+"}", true, reserve)
			case 2:
				add(ws+a+ws, a, true, reserve)
			case 3:
				add("["+a+","+b+ws+",]", "", false, reserve)
			case 4:
				add(b+ws+"#", "", false, reserve)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-compact", len(want), &wire) {
		if got != want[i] {
			log.Fatalf("fixture %d: Lean %q, want %q", i, got, want[i])
		}
	}
	fmt.Printf("%d encoding/json.Compact cases passed\n", len(want))
}
