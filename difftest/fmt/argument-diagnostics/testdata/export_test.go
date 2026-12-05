package fmt

import "reflect"

func GoLeanFmtArgumentDiagnostics(prefix []byte, verb rune) (string, string) {
	bad := pp{buf: append(buffer(nil), prefix...)}
	missing := pp{buf: append(buffer(nil), prefix...)}
	bad.badArgNum(verb)
	missing.missingArg(verb)
	return string(bad.buf), string(missing.buf)
}

func GoLeanFmtUnknownTypes(prefix []byte, bound int) []string {
	values := []reflect.Value{
		{}, reflect.ValueOf(0), reflect.ValueOf((*int)(nil)),
		reflect.Zero(reflect.TypeFor[any]()), reflect.ValueOf(map[string]int(nil)),
		reflect.Zero(reflect.ArrayOf(bound, reflect.TypeFor[byte]())),
	}
	output := make([]string, len(values))
	for i, value := range values {
		p := pp{buf: append(buffer(nil), prefix...)}
		p.unknownType(value)
		output[i] = string(p.buf)
	}
	return output
}

type goLeanDiagnosticString string

func (goLeanDiagnosticString) String() string {
	panic("diagnostic invoked String")
}

func GoLeanFmtBadVerb(prefix []byte, verb rune) ([]string, []bool) {
	cases := []struct {
		arg   any
		value reflect.Value
	}{
		{},
		{42, reflect.ValueOf(true)},
		{nil, reflect.ValueOf(true)},
		{goLeanDiagnosticString("raw"), reflect.Value{}},
	}
	output := make([]string, len(cases))
	erroring := make([]bool, len(cases))
	for i, entry := range cases {
		p := pp{buf: append(buffer(nil), prefix...), erroring: i%2 == 0}
		p.fmt.init(&p.buf)
		p.badVerb(entry.arg, entry.value, verb)
		output[i] = string(p.buf)
		erroring[i] = p.erroring
	}
	return output, erroring
}

func GoLeanFmtCatchPanic(prefix []byte, verb rune, method string) []string {
	cases := []struct{ raised, nilPointer, panicking bool }{
		{}, {true, false, false}, {true, true, true}, {true, false, true},
	}
	output := make([]string, len(cases))
	for i, entry := range cases {
		p := pp{buf: append(buffer(nil), prefix...), panicking: entry.panicking}
		saved := fmtFlags{widPresent: true, precPresent: true, sharp: true, plusV: true, zero: true}
		p.fmt = fmt{buf: &p.buf, fmtFlags: saved, wid: 11, prec: 7}
		var arg any = 42
		if entry.nilPointer {
			arg = (*int)(nil)
		}
		var rethrow any
		func() {
			defer func() { rethrow = recover() }()
			func() {
				defer p.catchPanic(arg, verb, method)
				if entry.raised {
					panic("boom")
				}
			}()
		}()
		if (rethrow != nil && rethrow != "boom") || p.fmt.fmtFlags != saved {
			panic("catchPanic changed flags or rethrew the wrong panic")
		}
		output[i] = Sprintf("%x,%t,%t,%d,%d", p.buf, rethrow != nil, p.panicking, p.fmt.wid, p.fmt.prec)
	}
	return output
}
