package template

import (
	"strings"
	"testing"
	"text/template/parse"
)

func TestGoLeanJoinRange(t *testing.T) {
	for _, initial := range []state{stateText, stateJS, stateError, stateDead} {
		for _, b := range []int{-1, int(stateText), int(stateJS), int(stateError), int(stateDead)} {
			for _, c := range []int{-1, int(stateText), int(stateJS), int(stateError), int(stateDead)} {
				build := func(s state) context {
					ctx := context{state: s}
					if s == stateError {
						ctx.err = &Error{Description: "prior", Line: 99}
					}
					return ctx
				}
				start := build(initial)
				var rc rangeContext
				if b >= 0 {
					jump := build(state(b))
					jump.n = &parse.BreakNode{Line: 17}
					rc.breaks = []context{jump}
				}
				if c >= 0 {
					jump := build(state(c))
					jump.n = &parse.ContinueNode{Line: 23}
					rc.continues = []context{jump}
				}
				wantState, wantLine, wantPrefix := initial, 0, ""
				var wantError *Error
				for i, code := range []int{b, c} {
					if code < 0 {
						continue
					}
					jump := state(code)
					prefix := []string{"at range loop break: ", "at range loop continue: "}[i]
					line := []int{17, 23}[i]
					switch {
					case wantState == stateError || jump == stateError:
						wantLine, wantPrefix = line, prefix+"prior"
						wantError = start.err
						if wantState != stateError {
							if i == 0 {
								wantError = rc.breaks[0].err
							} else {
								wantError = rc.continues[0].err
							}
						}
					case wantState == stateDead:
						wantState = jump
					case jump != stateDead && wantState != jump:
						wantLine, wantPrefix = line, prefix+"{{range}} branches end in different contexts:"
					}
					if wantLine != 0 {
						wantState = stateError
						break
					}
				}
				got := joinRange(start, &rc)
				if got.state != wantState {
					t.Fatalf("initial %v, break %d, continue %d: state %v, want %v", initial, b, c, got.state, wantState)
				}
				if wantLine != 0 && (got.err == nil || got.err.Line != wantLine ||
					!strings.HasPrefix(got.err.Description, wantPrefix) ||
					(wantError != nil && got.err != wantError) ||
					(wantError == nil && got.err.ErrorCode != ErrBranchEnd)) {
					t.Fatalf("initial %v, break %d, continue %d: error %v, want line %d and %q", initial, b, c, got.err, wantLine, wantPrefix)
				}
			}
		}
	}
}
