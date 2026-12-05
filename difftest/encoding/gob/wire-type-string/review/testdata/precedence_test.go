package gob

import "testing"

func TestGoLeanWireTypePrecedenceReview(t *testing.T) {
	check := func(w *wireType, want string) {
		t.Helper()
		if got := w.string(); got != want {
			t.Fatalf("wireType.string() bytes = %x, want %x", got, want)
		}
	}
	check(nil, "unknown type")
	check(&wireType{}, "unknown type")

	slots := []func(*wireType, CommonType){
		func(w *wireType, name CommonType) { w.ArrayT = &arrayType{CommonType: name} },
		func(w *wireType, name CommonType) { w.SliceT = &sliceType{CommonType: name} },
		func(w *wireType, name CommonType) { w.StructT = &structType{CommonType: name} },
		func(w *wireType, name CommonType) { w.MapT = &mapType{CommonType: name} },
		func(w *wireType, name CommonType) { w.GobEncoderT = &gobEncoderType{CommonType: name} },
		func(w *wireType, name CommonType) { w.BinaryMarshalerT = &gobEncoderType{CommonType: name} },
		func(w *wireType, name CommonType) { w.TextMarshalerT = &gobEncoderType{CommonType: name} },
	}
	const lead = "first\x00\xff"
	for i, first := range slots {
		for _, later := range slots[i+1:] {
			w := new(wireType)
			later(w, CommonType{Name: "later", Id: 2})
			first(w, CommonType{Name: lead, Id: 91})
			check(w, lead)
			first(w, CommonType{Id: 91})
			check(w, "")
		}
	}
	t.Log("44 independent calls across nil, vacant, and every ordered pair of descriptor slots")
}
