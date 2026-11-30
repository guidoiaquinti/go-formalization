package jsontext

import (
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/internal/jsonwire"
	"errors"
	"io"
	"strings"
	"testing"
)

type wrapProbe struct {
	opts jsonopts.Struct
	base int64
}

func (p *wrapProbe) options() *jsonopts.Struct { return &p.opts }
func (p *wrapProbe) offsetAt(pos int) int64    { return p.base + int64(pos) }
func (p *wrapProbe) AppendStackPointer(b []byte, where int) []byte {
	if where != -1 {
		panic("wrong pointer origin")
	}
	return append(b, "/base"...)
}

func TestGoLeanWrapSyntacticError(t *testing.T) {
	causes := []error{io.EOF, &ioError{"read", io.ErrClosedPipe}, io.ErrUnexpectedEOF,
		errors.New("ordinary"), &jsonwire.InvalidTextError{What: "bad"}, errMismatchDelim}
	contexts := []string{"", "at start of value", "after array element (expecting ',' or ']')",
		"after object value (expecting ',' or '}')"}
	for mode, prefix := range []string{"", "", "[0", "{\"x\":0"} {
		for cause, original := range causes {
			for suffix := range 2 {
				for legacy := range 2 {
					for _, offset := range []int64{0, 11} {
						probe := &wrapProbe{base: offset - int64(len(prefix))}
						var state interface {
							options() *jsonopts.Struct
							offsetAt(int) int64
							AppendStackPointer([]byte, int) []byte
						} = probe
						ptr := []string{"/base", "", "/0", "/x"}[mode]
						if mode != 0 {
							d := getBufferedDecoder([]byte(prefix))
							for range []int{0, 0, 2, 3}[mode] {
								if _, err := d.ReadToken(); err != nil {
									t.Fatal(err)
								}
							}
							d.s.buf = []byte(prefix + "é")
							d.s.baseOffset = probe.base
							state = &d.s
						}
						if legacy == 1 {
							state.options().Flags.Set(jsonflags.ReportErrorsWithLegacySemantics | 1)
						}
						input := original
						if suffix == 1 {
							input = &pointerSuffixError{error: original, reversePointer: []byte("/b/a")}
							ptr += "/a/b"
						}
						got := wrapSyntacticError(state, input, len(prefix), -1)
						if cause <= 1 && suffix == 0 {
							if got != original {
								t.Fatalf("cause %d: I/O error identity changed", cause)
							}
							continue
						}
						wantOffset := offset
						if legacy == 1 {
							wantOffset += []int64{1, 1, 0, 1, 3, 1}[cause]
						}
						rewritten := cause == 5 && mode != 0
						if rewritten {
							wantOffset += int64(legacy)
							if mode >= 2 {
								ptr = ptr[:strings.LastIndexByte(ptr, '/')]
							}
						}
						se, ok := got.(*SyntacticError)
						if !ok || se.ByteOffset != wantOffset || string(se.JSONPointer) != ptr {
							t.Fatalf("mode %d cause %d suffix %d legacy %d: got %#v, want offset %d pointer %q", mode, cause, suffix, legacy, got, wantOffset, ptr)
						}
						if rewritten {
							text, ok := se.Err.(*jsonwire.InvalidTextError)
							if !ok || text.What != "é" || text.Where != contexts[mode] {
								t.Fatalf("mode %d: wrong rewritten error %#v", mode, se.Err)
							}
						} else if se.Err != original {
							t.Fatalf("cause %d: underlying error identity changed", cause)
						}
					}
				}
			}
		}
	}
}
