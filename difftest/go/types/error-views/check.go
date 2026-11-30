package main

import (
	"fmt"
	"go/token"
	"go/types"
	"log"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	wire, want string
}

type cause struct{ message string }

func (c *cause) Error() string {
	if c == nil {
		return "typed nil"
	}
	return c.message
}

type panickingCause struct{}

func (*panickingCause) Error() string { panic("delegated failure") }

func capture(f func() string) (result string) {
	defer func() {
		if recover() != nil {
			result = "panic"
		}
	}()
	return f()
}

func encode(prefix, text string) string {
	var b strings.Builder
	b.WriteString(prefix)
	for _, c := range text {
		b.WriteByte(' ')
		b.WriteString(strconv.Itoa(int(c)))
	}
	return b.String()
}

func require(got, want string) {
	if got != want {
		log.Fatalf("Go returned %q, want %q", got, want)
	}
}

func positionRow(mode, offset int, filename, message string, soft bool) row {
	var fs *token.FileSet
	var pos token.Pos
	var line, column int
	var location string
	present := 1
	switch mode {
	case 0:
		filename, location = "", "-"
	case 1:
		filename = ""
		pos = 1
		present = 0
	case 2:
		fs = token.NewFileSet()
		pos = 1000
		filename, location = "", "-"
	case 3, 4, 5:
		fs = token.NewFileSet()
		f := fs.AddFile(filename, -1, 100)
		f.AddLine(30)
		pos = f.Pos(offset)
		line, column = 2, offset-29
		if mode == 4 {
			f.AddLineColumnInfo(30, filename, 70, 0)
			line, column = 70, 0
		}
		if mode == 5 {
			f.AddLineColumnInfo(30, filename, 70, 4)
			line, column = 70, offset-26
		}
		if filename != "" {
			location = filename + ":"
		}
		location += strconv.Itoa(line)
		if column != 0 {
			location += ":" + strconv.Itoa(column)
		}
	}
	value := types.Error{Fset: fs, Pos: pos, Msg: message, Soft: soft}
	want := "panic"
	if present != 0 {
		want = encode("ok", location+": "+message)
	}
	require(capture(func() string { return encode("ok", value.Error()) }), want)
	return row{encode(fmt.Sprintf("0 %d %d %d %d", present, line, column, len([]rune(filename))), filename+message), want}
}

func argumentRow(present, mode, index, identity int, message string) row {
	var inner error
	switch mode {
	case 1:
		inner = &cause{message}
	case 2:
		inner = (*cause)(nil)
		message = "typed nil"
	case 3:
		inner = &panickingCause{}
	}
	var value *types.ArgumentError
	if present != 0 {
		value = &types.ArgumentError{Index: index, Err: inner}
	}
	wantMessage, wantUnwrap := "panic", "panic"
	if present != 0 {
		if mode == 1 || mode == 2 {
			wantMessage = encode("ok", message)
		}
		wantUnwrap = "nil"
		if inner != nil {
			wantUnwrap = strconv.Itoa(identity)
		}
	}
	require(capture(func() string { return encode("ok", value.Error()) }), wantMessage)
	require(capture(func() string {
		result := value.Unwrap()
		if result != inner {
			return "wrong identity"
		}
		if result == nil {
			return "nil"
		}
		return strconv.Itoa(identity)
	}), wantUnwrap)
	return row{encode(fmt.Sprintf("1 %d %d %d %d", present, index, identity, mode), message), wantMessage + "|" + wantUnwrap}
}

func compare(rows []row) {
	var input strings.Builder
	for _, r := range rows {
		fmt.Fprintln(&input, r.wire)
	}
	results := check.LeanRows("godiff-go-types-error-views", len(rows), strings.NewReader(input.String()))
	for i, got := range results {
		if got != rows[i].want {
			log.Fatalf("Lean row %d (%s) returned %q, want %q", i, rows[i].wire, got, rows[i].want)
		}
	}
}

func main() {
	filenames := []string{"", "main.go", "mapped.go", "dir:part/名.go"}
	messages := []string{"", "invalid argument", "a: b", "二行\n" + "\x00"}
	var fixed []row
	for mode := range 6 {
		for _, name := range filenames {
			for _, message := range messages {
				fixed = append(fixed, positionRow(mode, 30, name, message, mode%2 == 0))
			}
		}
	}
	for present := range 2 {
		for mode := range 4 {
			for _, index := range []int{-1, 0, 1, 2147483647} {
				for _, message := range messages {
					fixed = append(fixed, argumentRow(present, mode, index, 1, message))
				}
			}
		}
	}
	compare(fixed)
	fmt.Printf("%d fixed go/types error-view rows\n", len(fixed))
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		rows := make([]row, 0, 40000)
		for i := range 20000 {
			message := messages[r.Intn(len(messages))] + strconv.Itoa(r.Int())
			rows = append(rows, positionRow(r.Intn(6), 30+r.Intn(70), filenames[r.Intn(len(filenames))], message, r.Intn(2) == 0))
			rows = append(rows, argumentRow(r.Intn(2), r.Intn(4), int(r.Int31())-1<<30, i+1, message))
		}
		compare(rows)
		fmt.Printf("seed=%d: %d pinned go/types error-view rows\n", seed, len(rows))
	}
}
