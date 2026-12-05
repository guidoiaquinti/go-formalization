package fmt

import (
	"io"
	"reflect"
)

type goleanString int

func (goleanString) String() string { return "str" }

type goleanError int

func (goleanError) String() string { return "str" }
func (goleanError) Error() string  { return "err" }

type goleanGoString int

func (goleanGoString) String() string   { return "str" }
func (goleanGoString) Error() string    { return "err" }
func (goleanGoString) GoString() string { return "gos" }

type goleanAllMethods int

func (goleanAllMethods) String() string   { return "str" }
func (goleanAllMethods) Error() string    { return "err" }
func (goleanAllMethods) GoString() string { return "gos" }
func (goleanAllMethods) Format(s State, verb rune) {
	io.WriteString(s, "fmt:"+string(verb))
}

type goleanFormatter int

func (goleanFormatter) Format(s State, verb rune) {
	io.WriteString(s, "fmt:"+string(verb))
}

func GoLeanFmtHandleMethods(kind int, verb rune, flags int) (bool, string) {
	args := []any{1, goleanString(1), goleanError(1), goleanGoString(1), goleanAllMethods(1), goleanFormatter(1)}
	p := pp{buf: buffer{':'}, erroring: flags&1 != 0, wrapErrs: flags&2 != 0}
	p.fmt.init(&p.buf)
	p.fmt.sharpV = flags&4 != 0
	handled := p.handleMethods(args[kind], reflect.Value{}, verb)
	return handled, string(p.buf)
}
