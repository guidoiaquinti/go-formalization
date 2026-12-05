package traceviewer

import (
	"encoding/json"
	"fmt"
	"internal/trace"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGoLeanBuildProfile(t *testing.T) {
	t.Run("function-key-collision", replayFunctionKeyCollision)
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_PROFILE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Records []struct {
			Frames []struct {
				PC, Line       uint64
				File, Function int
			}
			Count uint64
			Time  int64
		}
		Want string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	names := [...]string{"", "a", "ab", "bc", "c", "main", "trace.go"}
	for i, tc := range cases {
		var input []ProfileRecord
		for _, r := range tc.Records {
			var frames []trace.StackFrame
			for _, f := range r.Frames {
				frames = append(frames, trace.StackFrame{PC: f.PC, Func: names[f.Function], File: names[f.File], Line: f.Line})
			}
			input = append(input, ProfileRecord{Stack: frames, Count: r.Count, Time: time.Duration(r.Time)})
		}
		p := BuildProfile(input)
		var types, funcs, locs, samples []string
		for _, typ := range p.SampleType {
			types = append(types, typ.Type+":"+typ.Unit)
		}
		for _, f := range p.Function {
			if f.Name != f.SystemName {
				t.Fatalf("case %d: inconsistent name %+v", i, f)
			}
			funcs = append(funcs, fmt.Sprintf("%d:%s:%s", f.ID, f.Filename, f.Name))
		}
		for _, loc := range p.Location {
			if len(loc.Line) != 1 {
				t.Fatalf("case %d: location has %d lines", i, len(loc.Line))
			}
			line := loc.Line[0]
			if line.Function != p.Function[line.Function.ID-1] {
				t.Fatalf("case %d: function pointer was not interned", i)
			}
			locs = append(locs, fmt.Sprintf("%d:%d:%d:%d", loc.ID, loc.Address, line.Function.ID, line.Line))
		}
		for _, sample := range p.Sample {
			if len(sample.Value) != 2 {
				t.Fatalf("case %d: sample has %d values", i, len(sample.Value))
			}
			var ids []string
			for _, loc := range sample.Location {
				if loc != p.Location[loc.ID-1] {
					t.Fatalf("case %d: location pointer was not interned", i)
				}
				ids = append(ids, strconv.FormatUint(loc.ID, 10))
			}
			samples = append(samples, fmt.Sprintf("%d:%d:%s", sample.Value[0], sample.Value[1], strings.Join(ids, ",")))
		}
		got := fmt.Sprintf("%d:%s:%s|%s|%s|%s|%s", p.Period, p.PeriodType.Type, p.PeriodType.Unit,
			strings.Join(types, ";"), strings.Join(funcs, ";"), strings.Join(locs, ";"), strings.Join(samples, ";"))
		if got != tc.Want {
			t.Fatalf("case %d: got %q; want %q", i, got, tc.Want)
		}
	}
}

// Distinct (file, function) pairs should retain their own attribution.
func replayFunctionKeyCollision(t *testing.T) {
	p := BuildProfile([]ProfileRecord{{Stack: []trace.StackFrame{
		{PC: 1, File: "a", Func: "bc", Line: 10},
		{PC: 2, File: "ab", Func: "c", Line: 20},
	}}})
	if len(p.Location) != 2 || len(p.Function) != 1 ||
		p.Location[0].Line[0].Function != p.Location[1].Line[0].Function ||
		p.Location[1].Line[0].Function.Filename != "a" || p.Location[1].Line[0].Function.Name != "bc" {
		t.Fatalf("function-key collision witness changed: locations=%+v functions=%+v", p.Location, p.Function)
	}
	t.Log("PC 2 is attributed to a:bc; original frame is ab:c")
}
