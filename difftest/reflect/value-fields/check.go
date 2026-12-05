package main

import (
	"fmt"
	"log"
	"reflect"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fieldNumber int
type FieldLeaf struct{ Shared, Public, hidden fieldNumber }
type FieldLeft struct{ FieldLeaf }
type FieldRight struct{ *FieldLeaf }
type fieldPrivate struct{ Promoted, hidden fieldNumber }
type fieldRoot struct {
	*FieldLeaf
	fieldPrivate
	Shared fieldNumber
	Nested FieldLeaf
	hidden fieldNumber
}
type fieldBoth struct {
	FieldLeft
	FieldRight
	Local fieldNumber
}
type fieldHidden[T any] struct{ value T }

func fieldWrap[T any](v T, route int) (reflect.Value, *T) {
	switch route {
	case 0:
		return reflect.ValueOf(v), &v
	case 1:
		return reflect.ValueOf(&v).Elem(), &v
	default:
		h := &fieldHidden[T]{v}
		return reflect.ValueOf(h).Elem().Field(0), &h.value
	}
}

func fieldLeaf(at fieldNumber) FieldLeaf { return FieldLeaf{at, at + 1, at + 2} }

type fieldFixture struct {
	v         reflect.Value
	addresses map[int64]*fieldNumber
}

func makeFields(shape, route int, nilLeaf bool) fieldFixture {
	addresses := make(map[int64]*fieldNumber)
	add := func(p *fieldNumber) { addresses[int64(*p)] = p }
	addLeaf := func(p *FieldLeaf) {
		if p == nil {
			return
		}
		add(&p.Shared)
		add(&p.Public)
		add(&p.hidden)
	}
	withPtr := func(at fieldNumber) *FieldLeaf {
		if nilLeaf {
			return nil
		}
		p := fieldLeaf(at)
		return &p
	}
	var v reflect.Value
	switch shape {
	case 0:
	case 1:
		v = reflect.ValueOf(true)
	case 2:
		var s *FieldLeaf
		v, s = fieldWrap(fieldLeaf(10), route)
		addLeaf(s)
	case 3:
		var s *fieldRoot
		v, s = fieldWrap(fieldRoot{withPtr(40), fieldPrivate{70, 71}, 60, fieldLeaf(50), 61}, route)
		addLeaf(s.FieldLeaf)
		addLeaf(&s.Nested)
		add(&s.Shared)
		add(&s.hidden)
		add(&s.Promoted)
		add(&s.fieldPrivate.hidden)
	case 4:
		var s *fieldBoth
		v, s = fieldWrap(fieldBoth{FieldLeft{fieldLeaf(20)}, FieldRight{withPtr(30)}, 62}, route)
		addLeaf(&s.FieldLeft.FieldLeaf)
		addLeaf(s.FieldRight.FieldLeaf)
		add(&s.Local)
	default:
		sample := struct {
			Exported fieldNumber
			FieldLeft
			hidden fieldNumber
		}{63, FieldLeft{fieldLeaf(20)}, 64}
		value, s := fieldWrap(sample, route)
		v = value
		add(&s.Exported)
		addLeaf(&s.FieldLeft.FieldLeaf)
		add(&s.hidden)
	}
	return fieldFixture{v, addresses}
}

func captureField(method string, v reflect.Value, point *int, run func() string) (result string) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case *int:
			if p != point {
				panic(p)
			}
			result = "!callback"
		case *reflect.ValueError:
			if p.Method != "reflect.Value."+method && p.Method != "reflect.Value.Field" &&
				!(method == "FieldByNameFunc" && p.Method == "reflect.Value.Type") {
				panic(p)
			}
			result = fmt.Sprintf("!kind%d", p.Kind)
		case runtime.Error:
			if method != "FieldByNameFunc" || v.IsValid() || !strings.Contains(p.Error(), "nil pointer dereference") {
				panic(p)
			}
			result = "!nil-type"
		case string:
			switch p {
			case "reflect: Field index out of range":
				result = "!bounds"
			case "reflect: indirection through nil pointer to embedded struct":
				result = "!nil"
			case "reflect: FieldByNameFunc of non-struct type bool":
				if v.Kind() != reflect.Bool {
					panic(p)
				}
				result = "!kind1"
			default:
				panic(p)
			}
		default:
			panic(p)
		}
	}()
	return run()
}

func describeField(v reflect.Value, f fieldFixture) string {
	if !v.IsValid() {
		return "-"
	}
	var atom string
	switch v.Kind() {
	case reflect.Bool:
		if v.Type() != reflect.TypeFor[bool]() {
			panic("wrong bool descriptor")
		}
		atom = "bool"
	case reflect.Int:
		if v.Type() != reflect.TypeFor[fieldNumber]() {
			panic("wrong number descriptor")
		}
		n := v.Int()
		atom = fmt.Sprintf("n%d", n)
		if v.CanAddr() {
			dst := f.addresses[n]
			if dst == nil || v.Addr().Pointer() != reflect.ValueOf(dst).Pointer() {
				panic("wrong field backing identity")
			}
			if v.CanSet() {
				v.SetInt(n + 1000)
				if int64(*dst) != n+1000 {
					panic("writable field did not update backing")
				}
				v.SetInt(n)
			}
		}
	case reflect.Pointer:
		if v.Type() != reflect.TypeFor[*FieldLeaf]() {
			panic("wrong pointer descriptor")
		}
		atom = "p1"
		if v.IsNil() {
			atom = "p0"
		}
	case reflect.Struct:
		typeIDs := []reflect.Type{reflect.TypeFor[FieldLeaf](), reflect.TypeFor[FieldLeft](), reflect.TypeFor[FieldRight](),
			reflect.TypeFor[fieldPrivate](), reflect.TypeFor[fieldRoot](), reflect.TypeFor[fieldBoth](),
			reflect.TypeFor[struct {
				Exported fieldNumber
				FieldLeft
				hidden fieldNumber
			}]()}
		for i, t := range typeIDs {
			if v.Type() == t {
				atom = fmt.Sprintf("s%d", i+1)
				break
			}
		}
		if atom == "" {
			panic("wrong struct descriptor")
		}
	default:
		panic("unexpected field kind")
	}
	return fmt.Sprintf("%s:%t:%t:%t", atom, v.CanAddr(), v.CanSet(), v.CanInterface())
}

func observeFields(f fieldFixture, idx int, path []int, target string, mode int) string {
	v := f.v
	token := new(int)
	pred := func(field string) bool {
		switch mode {
		case 1:
			return field == "Shared" || field == "Public"
		case 2:
			return field == "Local" || field == "Promoted"
		case 3:
			return strings.HasPrefix(field, "Field")
		case 4:
			panic(token)
		default:
			return field == target
		}
	}
	return strings.Join([]string{
		captureField("Field", v, token, func() string { return describeField(v.Field(idx), f) }),
		captureField("FieldByIndex", v, token, func() string { return describeField(v.FieldByIndex(path), f) }),
		captureField("FieldByIndexErr", v, token, func() string {
			got, err := v.FieldByIndexErr(path)
			if err != nil {
				if got.IsValid() || err.Error() != "reflect: indirection through nil pointer to embedded struct field FieldLeaf" {
					panic(fmt.Sprintf("unexpected FieldByIndexErr result %v: %v", got, err))
				}
				return "nil-error"
			}
			return describeField(got, f)
		}),
		captureField("FieldByName", v, token, func() string { return describeField(v.FieldByName(target), f) }),
		captureField("FieldByNameFunc", v, token, func() string { return describeField(v.FieldByNameFunc(pred), f) }),
		captureField("NumField", v, token, func() string { return strconv.Itoa(v.NumField()) }),
	}, "|")
}

func run() error {
	names := []string{"Shared", "Public", "hidden", "Promoted", "FieldLeaf", "Nested", "Local", "Absent", "FieldLeft", "Exported", "fieldPrivate"}
	paths := [][]int{nil, {-1}, {0}, {1}, {2}, {4}, {5}, {0, 0}, {0, 1}, {0, 2}, {0, 0, 0}, {0, 0, 1}, {1, 0}, {1, 0, 0}, {1, 1}, {3, 0}, {4, 0}}
	var input strings.Builder
	var rows, wants []string
	for shape := range 6 {
		for route := range 3 {
			for nilLeaf := range 2 {
				f := makeFields(shape, route, nilLeaf == 1)
				for idx := -1; idx <= 5; idx++ {
					for _, path := range paths {
						for name, target := range names {
							for mode := range 5 {
								var row strings.Builder
								fmt.Fprintf(&row, "%d %d %d %d %d %d", shape, route, nilLeaf, idx, name, mode)
								for _, i := range path {
									fmt.Fprintf(&row, " %d", i)
								}
								rows = append(rows, row.String())
								input.WriteString(row.String() + "\n")
								wants = append(wants, observeFields(f, idx, path, target, mode))
							}
						}
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-fields", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive finite reflection field profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
