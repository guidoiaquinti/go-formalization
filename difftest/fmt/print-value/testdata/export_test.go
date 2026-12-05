package fmt

import "reflect"

type goleanPrintStruct struct {
	N     int
	Text  string
	Extra any
}

func GoLeanFmtPrintValue(kind, n int, verb rune, flags int) (string, any) {
	item := goleanPrintStruct{n, "界", nil}
	values := []any{nil, []int(nil), []int{n, -n}, map[string]int(nil),
		map[string]int{"z": -n, "a": n}, item, &item, nil, n, (*int)(nil), [3]byte{byte(n), 65, 255}}
	arg := values[kind]
	value := reflect.ValueOf(arg)
	if kind == 7 || kind == 8 {
		value = reflect.ValueOf(&arg).Elem()
	}
	p := pp{buf: buffer{':'}}
	p.fmt.init(&p.buf)
	p.fmt.plusV, p.fmt.sharpV = flags&1 != 0, flags&2 != 0
	p.printValue(value, verb, 0)
	return string(p.buf), arg
}
