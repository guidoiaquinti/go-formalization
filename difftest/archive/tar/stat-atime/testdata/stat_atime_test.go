package tar

import (
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

type statTimeFixture struct {
	sec, nsec int64
}

func TestGoLeanStatAtime(t *testing.T) {
	checkStatTime(t, "statAtime", "GOLEAN_TAR_STAT_ATIME", 0, statAtime)
}

func TestGoLeanStatCtime(t *testing.T) {
	checkStatTime(t, "statCtime", "GOLEAN_TAR_STAT_CTIME", 2, statCtime)
}

func checkStatTime(t *testing.T, name, output string, selected int, read func(*syscall.Stat_t) time.Time) {
	t.Helper()
	names := [3]string{"Atim", "Mtim", "Ctim"}
	switch runtime.GOOS {
	case "darwin", "freebsd", "netbsd":
		names = [3]string{"Atimespec", "Mtimespec", "Ctimespec"}
	}
	// The platform aliases differ, but each exact implementation calls
	// time.Unix on the selected timespec supplied by its tagged source.
	fields := func(st *syscall.Stat_t, index int) (sec, nsec reflect.Value) {
		t.Helper()
		value := reflect.ValueOf(st).Elem().FieldByName(names[index])
		if !value.IsValid() {
			t.Fatalf("no %s timespec on %s/%s", names[index], runtime.GOOS, runtime.GOARCH)
		}
		return value.FieldByName("Sec"), value.FieldByName("Nsec")
	}
	var rows strings.Builder
	observe := func(st *syscall.Stat_t, want [3]statTimeFixture) {
		t.Helper()
		got := read(st)
		if got.Unix() != want[selected].sec || int64(got.Nanosecond()) != want[selected].nsec {
			t.Fatalf("%s of %v = (%d, %d), want %v", name, want, got.Unix(), got.Nanosecond(), want[selected])
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d %d|%d %d\n",
			want[0].sec, want[0].nsec, want[1].sec, want[1].nsec, want[2].sec, want[2].nsec,
			got.Unix(), got.Nanosecond())
	}
	record := func(want [3]statTimeFixture) {
		t.Helper()
		var st syscall.Stat_t
		for i, time := range want {
			sec, nsec := fields(&st, i)
			if sec.OverflowInt(time.sec) || nsec.OverflowInt(time.nsec) {
				t.Fatalf("fixture %v does not fit %s/%s", time, runtime.GOOS, runtime.GOARCH)
			}
			sec.SetInt(time.sec)
			nsec.SetInt(time.nsec)
		}
		observe(&st, want)
	}
	for _, seconds := range []int64{-1 << 40, -1 << 31, -1, 0, 1, 1<<31 - 1, 1 << 31, 1 << 40} {
		for _, nanos := range []int64{0, 1, 17, 500000000, 999999999} {
			timestamps := [3]statTimeFixture{{seconds, nanos}, {seconds + 1, 4}, {seconds - 1, 7}}
			timestamps[0], timestamps[selected] = timestamps[selected], timestamps[0]
			record(timestamps)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			var timestamps [3]statTimeFixture
			for i := range timestamps {
				timestamps[i] = statTimeFixture{int64(random.Uint64N(1<<41)) - 1<<40, random.Int64N(1e9)}
			}
			record(timestamps)
		}
	}
	path := filepath.Join(t.TempDir(), "ordinary-file")
	if err := os.WriteFile(path, []byte("tar"), 0o600); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		t.Fatalf("unexpected stat metadata %T", info.Sys())
	}
	var native [3]statTimeFixture
	for i := range native {
		sec, nsec := fields(st, i)
		native[i] = statTimeFixture{sec.Int(), nsec.Int()}
	}
	observe(st, native)
	if err := os.WriteFile(os.Getenv(output), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
