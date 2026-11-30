package godebug

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type godebugFixture struct {
	Name, First, Second, Want string
	Known                     bool
}

func showSettingBytes(s string) string {
	bytes := make([]string, 0, len(s))
	for i := range len(s) {
		bytes = append(bytes, strconv.Itoa(int(s[i])))
	}
	return strings.Join(bytes, ",")
}

func settingResult(fn func() string) (result string) {
	defer func() {
		if value := recover(); value != nil {
			result = "panic:" + showSettingBytes(fmt.Sprint(value))
		}
	}()
	return showSettingBytes(fn())
}

func testSettingTrace(t *testing.T, c godebugFixture) string {
	t.Helper()
	if err := os.Setenv("GODEBUG", c.First); err != nil {
		t.Fatal(err)
	}
	setting := New(c.Name)
	if setting == nil || New(c.Name) == setting {
		t.Fatal("New did not allocate a distinct setting")
	}
	name := reflect.ValueOf(setting).Elem().FieldByName("name").String()
	original := settingResult(setting.Value)
	direct := settingResult(func() string { return Value(c.Name) })
	repeat := settingResult(setting.Value)
	if err := os.Setenv("GODEBUG", c.Second); err != nil {
		t.Fatal(err)
	}
	current := settingResult(setting.Value)
	newCurrent := settingResult(func() string { return Value(c.Name) })
	return strings.Join([]string{showSettingBytes(name), original, direct, repeat, current, newCurrent}, "|")
}

func TestGoLeanCryptoGodebug(t *testing.T) {
	t.Setenv("GODEBUG", "")
	file, err := os.Open(os.Getenv("GOLEAN_CRYPTO_GODEBUG"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c godebugFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d pinned setting traces", i)
				return
			}
			t.Fatal(err)
		}
		if got := testSettingTrace(t, c); got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c, got, c.Want)
		}
	}
}
