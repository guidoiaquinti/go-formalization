package elf

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

var goLeanCloseError = errors.New("scripted close")

type goLeanClosePanic struct{}

type goLeanCloser struct {
	states []string
	calls  int
}

func (c *goLeanCloser) Close() error {
	c.calls++
	if len(c.states) == 0 {
		return nil
	}
	state := c.states[0]
	c.states = c.states[1:]
	switch state {
	case "error":
		return goLeanCloseError
	case "panic":
		panic(goLeanClosePanic{})
	default:
		return nil
	}
}

func goLeanCapture(f func() string) (result string) {
	defer func() {
		if failure := recover(); failure != nil {
			switch err := failure.(type) {
			case goLeanClosePanic:
				result = "panic"
				return
			case runtime.Error:
				if strings.Contains(err.Error(), "nil pointer dereference") {
					result = "panic"
					return
				}
			}
			panic(failure)
		}
	}()
	return f()
}

func goLeanName(key int) string {
	switch key {
	case 0:
		return ""
	case 1:
		return "\x00"
	default:
		return ".section" + strconv.Itoa(key)
	}
}

func TestGoLeanELFFileAccess(t *testing.T) {
	out, err := os.Create(os.Getenv("GOLEAN_ELF_FILE_ACCESS"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	writer := bufio.NewWriter(out)
	schedules := [][]string{nil, {}, {"error"}, {"panic"}, {"panic", "error"}, {"panic", "panic", "panic", "panic"}}
	type descriptor struct {
		name int
		typ  SectionType
	}
	add := func(mode, name int, kind SectionType, descriptors []descriptor) {
		file := &File{}
		closer := &goLeanCloser{states: schedules[mode]}
		if mode != 0 {
			file.closer = closer
		}
		var trace []string
		pending := mode != 0
		remaining := schedules[mode]
		for range 4 {
			calls := closer.calls
			reply := goLeanCapture(func() string {
				switch err := file.Close(); err {
				case nil:
					return "ok"
				case goLeanCloseError:
					return "error"
				default:
					t.Fatalf("unexpected closer error %v", err)
					return ""
				}
			})
			expected, called := "ok", pending
			if pending && len(remaining) != 0 {
				expected, remaining = remaining[0], remaining[1:]
			}
			pending = pending && expected == "panic"
			if reply != expected || (closer.calls != calls) != called || closer.calls-calls > 1 ||
				(file.closer != nil) != pending || (pending && file.closer != closer) {
				t.Fatalf("mode %d: unexpected close state %q %d %v", mode, reply, closer.calls-calls, file.closer)
			}
			trace = append(trace, fmt.Sprintf("%s:%t:%t", reply, closer.calls != calls, file.closer != nil))
		}
		for _, x := range descriptors {
			var s *Section
			if x.name >= 0 {
				s = &Section{SectionHeader: SectionHeader{Name: goLeanName(x.name), Type: x.typ}}
			}
			file.Sections = append(file.Sections, s)
		}
		render := func(section *Section) string {
			if section == nil {
				return "none"
			}
			for i, candidate := range file.Sections {
				if candidate == section {
					return strconv.Itoa(i)
				}
			}
			t.Fatal("lookup returned a detached pointer")
			return ""
		}
		expected := func(matches func(descriptor) bool) string {
			for i, x := range descriptors {
				if x.name < 0 {
					return "panic"
				}
				if matches(x) {
					return strconv.Itoa(i)
				}
			}
			return "none"
		}
		byName := goLeanCapture(func() string { return render(file.Section(goLeanName(name))) })
		byType := goLeanCapture(func() string { return render(file.SectionByType(kind)) })
		if byName != expected(func(x descriptor) bool { return x.name == name }) ||
			byType != expected(func(x descriptor) bool { return x.typ == kind }) {
			t.Fatalf("lookup name=%d kind=%d descriptors=%v: named=%q typed=%q", name, kind, descriptors, byName, byType)
		}
		fmt.Fprintf(writer, "%d %d %d", mode, name, kind)
		for _, x := range descriptors {
			fmt.Fprintf(writer, " %d %d", x.name, x.typ)
		}
		fmt.Fprintf(writer, "\t%s | %s | %s\n", strings.Join(trace, ","), byName, byType)
	}
	for mode := range schedules {
		for _, sections := range [][]descriptor{nil, {{0, 0}}, {{1, 0}, {1, 2}},
			{{2, 1}, {-1, 0}, {0, 2}}, {{0, SHT_PROGBITS}, {2, SHT_PROGBITS}, {1, math.MaxUint32}}} {
			for name := range 3 {
				for _, kind := range []SectionType{0, 1, 2, math.MaxUint32} {
					add(mode, name, kind, sections)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 8))
		for i := range 16800 {
			sections := make([]descriptor, random.IntN(9))
			kind := func() SectionType {
				if i%2 == 0 {
					return SectionType(random.IntN(6))
				}
				return SectionType(random.Uint32())
			}
			for j := range sections {
				key := random.IntN(7) - 1
				sections[j] = descriptor{key, kind()}
			}
			name, typ := random.IntN(7), kind()
			if len(sections) != 0 && i%4 == 0 {
				candidate := sections[random.IntN(len(sections))]
				name, typ = max(0, candidate.name), candidate.typ
			}
			add(i%len(schedules), name, typ, sections)
		}
	}
	if err := writer.Flush(); err != nil {
		t.Fatal(err)
	}
}
