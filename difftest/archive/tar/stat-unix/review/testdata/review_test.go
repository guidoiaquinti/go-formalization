package tar

import (
	"io/fs"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type statReviewInfo struct {
	fs.FileInfo
	stat any
}

func (info statReviewInfo) Sys() any { return info.stat }

func TestGoLeanReviewStatUnix(t *testing.T) {
	st := syscall.Stat_t{Uid: 4000000001, Gid: 4000000002}
	times := [3]string{"Atim", "Mtim", "Ctim"}
	var major, minor int64
	rdev := reflect.ValueOf(&st.Rdev).Elem()
	switch runtime.GOOS {
	case "darwin":
		times = [3]string{"Atimespec", "Mtimespec", "Ctimespec"}
		rdev.SetInt(-2128394905) // signed representation of 0x81234567
		major, minor = 129, 2311527
	case "linux":
		rdev.SetUint(0x9abcdeff12345678)
		major, minor = 2596066390, 4025557880
	default:
		t.Skip("reviewed device layouts are Darwin and Linux")
	}
	fields := reflect.ValueOf(&st).Elem()
	for i, moment := range [3][2]int64{{-5, 999999999}, {44, 9}, {3, 17}} {
		field := fields.FieldByName(times[i])
		field.FieldByName("Sec").SetInt(moment[0])
		field.FieldByName("Nsec").SetInt(moment[1])
	}
	for _, flag := range []byte{TypeReg, TypeChar, TypeBlock} {
		h := Header{
			Typeflag: flag, Name: "kept/name", Uname: "kept-user", Gname: "kept-group",
			Devmajor: -(1 << 43), Devminor: 1 << 44, ModTime: time.Unix(-8, 4), Mode: 0o640,
		}
		want := h
		want.Uid = int(st.Uid)
		want.Gid = int(st.Gid)
		want.AccessTime = time.Unix(-5, 999999999)
		want.ChangeTime = time.Unix(3, 17)
		if flag == TypeChar || flag == TypeBlock {
			want.Devmajor, want.Devminor = major, minor
		}
		if err := statUnix(statReviewInfo{stat: &st}, &h, false); err != nil || !reflect.DeepEqual(h, want) {
			t.Fatalf("flag %c got %#v and %v, want %#v", flag, h, err, want)
		}
		if err := statUnix(statReviewInfo{stat: st}, &h, false); err != nil || !reflect.DeepEqual(h, want) {
			t.Fatalf("non-pointer Sys changed header for flag %c: %#v and %v", flag, h, err)
		}
	}
}
