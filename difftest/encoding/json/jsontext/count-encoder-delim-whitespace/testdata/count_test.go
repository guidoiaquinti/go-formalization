package jsontext

import (
	"bytes"
	"encoding/json/internal/jsonflags"
	"strings"
	"testing"
)

func TestGoLeanEncoderDelimWhitespace(t *testing.T) {
	states := []stateEntry{0, 1, 0, 1, 0x8000000000000000, 0x8000000000000001, 0x8000000000000002}
	cases := 0
	for phase, state := range states {
		for depth := range 4 {
			if (phase < 2) != (depth == 0) {
				continue
			}
			for bits := range 8 {
				for _, leading := range []int{0, 1, 5} {
					for _, indent := range []int{0, 1, 7} {
						var e encoderState
						e.Tokens = stateMachine{Last: state, Stack: make([]stateEntry, depth)}
						e.IndentPrefix = strings.Repeat(" ", leading)
						e.Indent = strings.Repeat("\t", indent)
						for i, flag := range []jsonflags.Bools{jsonflags.SpaceAfterColon, jsonflags.SpaceAfterComma, jsonflags.Multiline} {
							e.Flags.Set(flag | jsonflags.Bools(bits>>i&1))
						}
						count := 0
						if phase == 3 || phase == 6 {
							count = 1 + (bits >> 1 & 1)
						}
						if phase == 5 {
							count = 1 + (bits & 1)
						} else if depth > 0 && bits&4 != 0 {
							count += 1 + leading + depth*indent
						}
						actual := e.CountNextDelimWhitespace()
						emitted := len(e.appendWhitespace(e.Tokens.MayAppendDelim(nil, '"'), '"'))
						if actual != count || actual != emitted {
							t.Fatalf("phase=%d depth=%d flags=%d prefix=%d indent=%d: got %d, expected %d, emitted %d", phase, depth, bits, leading, indent, actual, count, emitted)
						}
						cases++
						for _, next := range []Kind{'"', ']', '}'} {
							closing := next != '"'
							want := []byte{255, 0}
							switch {
							case phase == 5:
								if bits&1 != 0 {
									want = append(want, ' ')
								}
							default:
								if !closing && (phase == 3 || phase == 6) && bits&2 != 0 {
									want = append(want, ' ')
								}
								if bits&4 != 0 && depth > 0 && (!closing || phase == 3 || phase == 6) {
									repeats := depth
									if closing {
										repeats--
									}
									want = append(want, '\n')
									want = append(want, strings.Repeat(" ", leading)...)
									want = append(want, strings.Repeat("\t", repeats*indent)...)
								}
							}
							if got := e.appendWhitespace([]byte{255, 0}, next); !bytes.Equal(got, want) {
								t.Fatalf("phase %d depth %d flags %d next %q: got %q, expected %q", phase, depth, bits, next, got, want)
							}
						}
						n := depth - 1
						want := []byte{255, 0}
						if n != 0 {
							want = append(want, '\n')
							want = append(want, strings.Repeat(" ", leading)...)
							want = append(want, strings.Repeat("\t", max(n-1, 0)*indent)...)
						}
						if got := e.AppendIndent([]byte{255, 0}, n); !bytes.Equal(got, want) {
							t.Fatalf("AppendIndent(%d): got %q, expected %q", n, got, want)
						}
					}
				}
			}
		}
	}
	t.Logf("%d counts, %d whitespace prefixes and %d indent cases passed", cases, 3*cases, cases)
}
