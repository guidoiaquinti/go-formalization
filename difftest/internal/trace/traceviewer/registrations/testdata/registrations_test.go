package traceviewer

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"runtime"
	"testing"
)

func TestGoLeanRegistrations(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_REGISTRATIONS"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID, Old                       uint64
		Rule, Resources, Tasks, Index int
		Name                          []byte
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("filter panic")
	capture := func(call func()) (value any) {
		defer func() { value = recover() }()
		call()
		return nil
	}
	for i, tc := range cases {
		e := Emitter{resourceType: "prior", filter: func(uint64) bool { panic("previous filter called") }}
		if tc.Resources != 0 {
			e.resources = map[uint64]string{tc.Old: "\x01"}
		}
		if tc.Tasks != 0 {
			e.tasks = map[uint64]task{tc.Old: {"\x02", 7}}
		}
		wantResources, wantTasks := maps.Clone(e.resources), maps.Clone(e.tasks)
		name := string(tc.Name)
		e.SetResourceType(name)
		var calls []uint64
		var filter func(uint64) bool
		if tc.Rule != 0 {
			filter = func(id uint64) bool {
				calls = append(calls, id)
				if tc.Rule == 3 {
					panic(sentinel)
				}
				return tc.Rule == 1 && id == tc.ID
			}
		}
		e.SetResourceFilter(filter)
		if e.resourceType != name || (e.filter == nil) != (filter == nil) || len(calls) != 0 {
			t.Fatalf("case %d: setters left unexpected resource state", i)
		}
		got := capture(func() { e.Resource(tc.ID, name) })
		switch {
		case tc.Rule == 3:
			if got != sentinel {
				t.Fatalf("case %d: Resource panic %v, want %v", i, got, sentinel)
			}
		case tc.Rule == 2:
			if got != nil {
				t.Fatalf("case %d: rejected Resource panicked: %v", i, got)
			}
		case wantResources == nil:
			if _, ok := got.(runtime.Error); !ok {
				t.Fatalf("case %d: nil-resource-map panic %v", i, got)
			}
		default:
			if got != nil {
				t.Fatalf("case %d: Resource panicked: %v", i, got)
			}
			wantResources[tc.ID] = name
		}
		if (tc.Rule == 0 && len(calls) != 0) || (tc.Rule != 0 && (len(calls) != 1 || calls[0] != tc.ID)) {
			t.Fatalf("case %d: filter calls %v", i, calls)
		}
		got = capture(func() { e.Task(tc.ID, name, tc.Index) })
		if wantTasks == nil {
			if _, ok := got.(runtime.Error); !ok {
				t.Fatalf("case %d: nil-task-map panic %v", i, got)
			}
		} else {
			if got != nil {
				t.Fatalf("case %d: Task panicked: %v", i, got)
			}
			wantTasks[tc.ID] = task{name, tc.Index}
		}
		if !maps.Equal(e.resources, wantResources) || !maps.Equal(e.tasks, wantTasks) ||
			(e.resources == nil) != (wantResources == nil) || (e.tasks == nil) != (wantTasks == nil) {
			t.Fatalf("case %d: resources %+v tasks %+v, want %+v and %+v", i, e.resources, e.tasks, wantResources, wantTasks)
		}
	}
}
