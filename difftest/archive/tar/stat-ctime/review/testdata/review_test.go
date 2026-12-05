package tar

import (
	"reflect"
	"runtime"
	"syscall"
	"testing"
)

func TestGoLeanReviewStatCtime(t *testing.T) {
	names := [3]string{"Atim", "Mtim", "Ctim"}
	switch runtime.GOOS {
	case "darwin", "freebsd", "netbsd":
		names = [3]string{"Atimespec", "Mtimespec", "Ctimespec"}
	}
	var stat syscall.Stat_t
	fields := reflect.ValueOf(&stat).Elem()
	times := [3][2]int64{{6, 8}, {2, 1}, {-1, 999999999}}
	for i, name := range names {
		field := fields.FieldByName(name)
		if !field.IsValid() {
			t.Fatalf("no %s on %s/%s", name, runtime.GOOS, runtime.GOARCH)
		}
		field.FieldByName("Sec").SetInt(times[i][0])
		field.FieldByName("Nsec").SetInt(times[i][1])
	}
	if got := statCtime(&stat); got.Unix() != -1 || got.Nanosecond() != 999999999 {
		t.Fatalf("statCtime = (%d, %d), want pre-epoch change instant", got.Unix(), got.Nanosecond())
	}
}
