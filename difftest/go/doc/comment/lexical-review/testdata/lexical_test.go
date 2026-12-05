package comment

import "testing"

type reviewBlock struct{}

func (reviewBlock) block() {}

func TestGoLeanListLexicalReview(t *testing.T) {
	for _, block := range []Block{nil, (*Heading)(nil), reviewBlock{}, &List{ForceBlankBefore: true, Items: []*ListItem{nil}}} {
		if !blankBefore(block) {
			t.Errorf("blankBefore(%T) = false", block)
		}
	}
	if blankBefore(&List{Items: []*ListItem{{Content: []Block{&Paragraph{}}}}}) {
		t.Error("unforced single-paragraph list should not request a preceding blank")
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("a typed nil list should reach List.BlankBefore and panic")
			}
		}()
		blankBefore((*List)(nil))
	}()

	for _, test := range []struct{ input, want string }{
		{"", "1"}, {"009", "010"}, {"99", "100"}, {"a8", "a9"},
		{"/9", "00"}, {"\xff9", "100"},
	} {
		if got := inc(test.input); got != test.want {
			t.Errorf("inc(%q) = %q, want %q", test.input, got, test.want)
		}
	}

	for _, test := range []struct {
		input, number, rest string
		ok                  bool
	}{
		{"\u00a0•\ttext \u00a0", "", "\ttext", true},
		{" 009)  body ", "009", "  body", true},
		{"0.\tword", "0", "\tword", true},
		{"*\u00a0text", "", "", false},
		{"1.text", "", "", false},
		{"+ \u00a0", "", "", false},
	} {
		number, rest, ok := listMarker(test.input)
		if number != test.number || rest != test.rest || ok != test.ok || isList(test.input) != test.ok {
			t.Errorf("list helpers on %q: marker=(%q, %q, %t), list=%t", test.input, number, rest, ok, isList(test.input))
		}
	}

	for _, test := range []struct {
		input, prefix string
		isName        bool
	}{
		{"Ω9", "Ω9", true}, {"é9", "é9", false}, {"ǅ", "ǅ", false},
		{"_X", "_X", false}, {"9X", "", false}, {"X١", "X", false},
		{"X\xffY", "X", false}, {"X.Y", "X", false}, {"X_", "X_", true},
	} {
		id, ok := ident(test.input)
		if id != test.prefix || ok != (test.prefix != "") || isName(test.input) != test.isName {
			t.Errorf("identifier helpers on %q: ident=(%q, %t), isName=%t", test.input, id, ok, isName(test.input))
		}
	}
}
