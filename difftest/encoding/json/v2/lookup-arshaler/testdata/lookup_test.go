package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

type leanDefaultBool bool
type leanMethodBool bool

func (leanMethodBool) MarshalJSON() ([]byte, error) { return []byte(`"method"`), nil }

func TestGoLeanLookupArshaler(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_LOOKUP_ARSHALER"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Kind, Mode int
		Expected   string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 9 {
		t.Fatalf("got %d cases, want 9", len(rows))
	}
	inputs := []any{leanDefaultBool(true), leanMethodBool(true), time.Duration(7)}
	for _, row := range rows {
		input := reflect.ValueOf(inputs[row.Kind])
		typ := input.Type()
		previous, found := lookupArshalerCache.LoadAndDelete(typ)
		if found {
			defer lookupArshalerCache.Store(typ, previous)
		}
		sentinel := new(arshaler)
		var selected *arshaler
		switch row.Mode {
		case 0:
			selected = lookupArshaler(typ)
		case 1:
			lookupArshalerCache.Store(typ, sentinel)
			selected = lookupArshaler(typ)
		case 2:
			start := make(chan struct{})
			results := make(chan *arshaler, 8)
			for range cap(results) {
				go func() {
					<-start
					results <- lookupArshaler(typ)
				}()
			}
			close(start)
			selected = <-results
			for range cap(results) - 1 {
				if got := <-results; got != selected {
					t.Errorf("type %s: concurrent lookup returned a different arshaler", typ)
				}
			}
		}
		stored, ok := lookupArshalerCache.LoadAndDelete(typ)
		if !ok || stored != selected || selected == nil {
			t.Fatalf("row %+v: lookup result differs from cache", row)
		}
		result := "sentinel"
		if selected != sentinel {
			if selected.marshal == nil || selected.unmarshal == nil {
				t.Fatalf("row %+v: missing arshaler functions", row)
			}
			var out bytes.Buffer
			enc := jsontext.NewEncoder(&out)
			v := reflect.New(typ).Elem()
			v.Set(input)
			err := selected.marshal(enc, addressableValue{v, false}, enc.Options().(*jsonopts.Struct))
			output := strings.TrimSuffix(out.String(), "\n")
			if err != nil {
				se, ok := err.(*SemanticError)
				if !ok || se.GoType != typ || !strings.Contains(err.Error(), "no default representation") || out.Len() != 0 {
					t.Fatalf("row %+v: output %q, error %v", row, out.String(), err)
				}
				output = "duration-error"
			}
			result = fmt.Sprintf("%s|%t", output, selected.nonDefault)
		}
		if result += "|cached"; result != row.Expected {
			t.Fatalf("row %+v: got %q", row, result)
		}
	}
	t.Logf("%d lookupArshaler cases passed", len(rows))
}
