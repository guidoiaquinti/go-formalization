package reflect_test

import (
	"reflect"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

const methodPrefix = "reflect.Value."
const pointerPrefix = "reflect.(*Value)."

func asciiUpper(s string) bool { return s != "" && s[0] >= 'A' && s[0] <= 'Z' }

func recognizedFrame(name string, uppercase func(string) bool) bool {
	suffix, ok := strings.CutPrefix(name, methodPrefix)
	return ok && uppercase(suffix)
}

func pickFrame(frames []string, limit int, match func(string) bool, last bool) string {
	name := "unknown method"
	for _, frame := range frames[:min(len(frames), limit)] {
		if match(frame) {
			name = frame
			if !last {
				return name
			}
		}
	}
	return name
}

func TestGoLeanValueMethodNameControl(t *testing.T) {
	v := reflect.ValueOf(1)
	fixtures := []struct {
		name  string
		want  string
		call  func() string
		chain []string
	}{
		{"package function", "unknown method", func() string { return reflect.GoLeanNameDirect() }, []string{"reflect.GoLeanNameDirect"}},
		{"ASCII lower endpoint", methodPrefix + "AGoLeanReflectName", func() string { return v.AGoLeanReflectName() }, []string{methodPrefix + "AGoLeanReflectName"}},
		{"ASCII upper endpoint", methodPrefix + "ZGoLeanReflectName", func() string { return v.ZGoLeanReflectName() }, []string{methodPrefix + "ZGoLeanReflectName"}},
		{"Unicode only", "unknown method", func() string { return v.ÉtageGoLeanReflectName() }, []string{methodPrefix + "ÉtageGoLeanReflectName"}},
		{"lowercase plus exported", methodPrefix + "GoLeanNameViaPrivate", func() string { return v.GoLeanNameViaPrivate() }, []string{methodPrefix + "goleanLowerReflectName", methodPrefix + "GoLeanNameViaPrivate"}},
		{"Unicode plus ASCII", methodPrefix + "GoLeanNameViaUnicode", func() string { return v.GoLeanNameViaUnicode() }, []string{methodPrefix + "ÉtageGoLeanReflectName", methodPrefix + "GoLeanNameViaUnicode"}},
		{"two eligible frames", methodPrefix + "ZGoLeanReflectName", func() string { return v.GoLeanNameViaEligible() }, []string{methodPrefix + "ZGoLeanReflectName", methodPrefix + "GoLeanNameViaEligible"}},
		{"fifth including self", methodPrefix + "GoLeanNameFifth", func() string { return v.GoLeanNameFifth() }, []string{"reflect.goleanName1", "reflect.goleanName2", "reflect.goleanName3", methodPrefix + "GoLeanNameFifth"}},
		{"sixth including self", "unknown method", func() string { return v.GoLeanNameSixth() }, []string{"reflect.goleanName1", "reflect.goleanName2", "reflect.goleanName3", "reflect.goleanName4", methodPrefix + "GoLeanNameSixth"}},
		{"pointer receiver only", "unknown method", func() string { return (&v).GoLeanControlPointer() }, []string{pointerPrefix + "GoLeanControlPointer"}},
		{"pointer receiver plus value receiver", methodPrefix + "GoLeanControlViaPointer", func() string { return v.GoLeanControlViaPointer() }, []string{pointerPrefix + "GoLeanControlPointer", methodPrefix + "GoLeanControlViaPointer"}},
		{"lowercase only", "unknown method", func() string { return reflect.GoLeanControlPrivateOnly(v) }, []string{methodPrefix + "goleanLowerReflectName", "reflect.GoLeanControlPrivateOnly"}},
	}
	valid := func(frame string) bool { return recognizedFrame(frame, asciiUpper) }
	for _, impl := range []struct {
		name     string
		mutant   func([]string) string
		failures int
	}{
		{"Go", nil, 0},
		{"last eligible", func(frames []string) string { return pickFrame(frames, 5, valid, true) }, 1},
		{"four frames", func(frames []string) string { return pickFrame(frames, 4, valid, false) }, 1},
		{"six frames", func(frames []string) string { return pickFrame(frames, 6, valid, false) }, 1},
		{"Unicode uppercase", func(frames []string) string {
			return pickFrame(frames, 5, func(frame string) bool {
				return recognizedFrame(frame, func(s string) bool {
					r, _ := utf8.DecodeRuneInString(s)
					return unicode.IsUpper(r)
				})
			}, false)
		}, 2},
		{"accept every suffix", func(frames []string) string {
			return pickFrame(frames, 5, func(frame string) bool {
				return recognizedFrame(frame, func(s string) bool { return s != "" })
			}, false)
		}, 4},
		{"include pointer receivers", func(frames []string) string {
			return pickFrame(frames, 5, func(frame string) bool {
				s, pointer := strings.CutPrefix(frame, pointerPrefix)
				return valid(frame) || pointer && asciiUpper(s)
			}, false)
		}, 2},
	} {
		var bad []string
		for _, fixture := range fixtures {
			var got string
			if impl.mutant == nil {
				got = fixture.call()
			} else {
				frames := append([]string{"reflect.valueMethodName"}, fixture.chain...)
				got = impl.mutant(frames)
			}
			if got != fixture.want {
				bad = append(bad, fixture.name+": "+got)
			}
		}
		if len(bad) != impl.failures {
			t.Fatalf("%s: %d mismatches, want %d (%v)", impl.name, len(bad), impl.failures, bad)
		}
		t.Logf("%s: %d/%d mismatches %v", impl.name, len(bad), len(fixtures), bad)
	}
}
