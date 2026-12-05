package gob

import (
	"fmt"
	"testing"
)

type customReviewName struct {
	CommonType
}

func (customReviewName) name() string { return "method\x00\xff" }

func TestGoLeanTypeIDNameReview(t *testing.T) {
	typeLock.Lock()
	defer typeLock.Unlock()
	saved := idToTypeSlice
	defer func() { idToTypeSlice = saved }()
	idToTypeSlice = []gobType{
		&CommonType{Name: "reserved"},
		&arrayType{CommonType: CommonType{Name: "array\n\xff"}, Elem: tString, Len: 2},
		&customReviewName{CommonType{Name: "field"}},
		(*CommonType)(nil),
		nil,
		&CommonType{Name: ""},
	}
	type outcome struct {
		name  string
		panic bool
	}
	observe := func(name func(typeId) string, id typeId) (result outcome) {
		defer func() { result.panic = recover() != nil }()
		result.name = name(id)
		return
	}
	fixtures := []struct {
		id   typeId
		want outcome
	}{
		{-1, outcome{name: "<nil>"}},
		{0, outcome{name: "<nil>"}},
		{1, outcome{name: "array\n\xff"}},
		{2, outcome{name: "method\x00\xff"}},
		{3, outcome{panic: true}},
		{4, outcome{name: "<nil>"}},
		{5, outcome{name: ""}},
		{6, outcome{name: "<nil>"}},
	}
	trials := []struct {
		label string
		call  func(typeId) string
		want  int
	}{
		{"actual", typeId.name, 0},
		{"accept reserved zero", func(id typeId) string {
			if typ := idToType(id); typ != nil {
				return typ.name()
			}
			return "<nil>"
		}, 1},
		{"render debug string", func(id typeId) string { return id.string() }, 2},
		{"treat typed nil as absent", func(id typeId) string {
			if typ, ok := id.gobType().(*CommonType); ok && typ == nil {
				return "<nil>"
			}
			return id.name()
		}, 1},
	}
	for _, trial := range trials {
		var rejected int
		for _, fixture := range fixtures {
			if got := observe(trial.call, fixture.id); got != fixture.want {
				rejected++
				if trial.want == 0 {
					t.Errorf("id %d: got %+v, want %+v", fixture.id, got, fixture.want)
				}
			}
		}
		if rejected != trial.want {
			t.Errorf("%s: %d mismatches, want %d", trial.label, rejected, trial.want)
		}
		fmt.Printf("%s: %d/%d mismatches\n", trial.label, rejected, len(fixtures))
	}
}
