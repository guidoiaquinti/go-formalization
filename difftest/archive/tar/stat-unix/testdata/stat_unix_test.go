package tar

import (
	"fmt"
	"io/fs"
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

type statUnixInfo struct {
	fs.FileInfo
	system any
}

func (info statUnixInfo) Sys() any { return info.system }

type unixInstant struct {
	sec, nsec int64
}

func TestGoLeanStatUnix(t *testing.T) {
	names := [3]string{"Atim", "Mtim", "Ctim"}
	platform := 2
	switch runtime.GOOS {
	case "linux":
		platform = 0
	case "darwin":
		platform = 1
	}
	switch runtime.GOOS {
	case "darwin", "freebsd", "netbsd":
		names = [3]string{"Atimespec", "Mtimespec", "Ctimespec"}
	}
	fields := func(st *syscall.Stat_t, index int) (sec, nsec reflect.Value) {
		t.Helper()
		value := reflect.ValueOf(st).Elem().FieldByName(names[index])
		if !value.IsValid() {
			t.Fatalf("no %s on %s/%s", names[index], runtime.GOOS, runtime.GOARCH)
		}
		return value.FieldByName("Sec"), value.FieldByName("Nsec")
	}
	header := func(flag byte) Header {
		return Header{
			Typeflag: flag, Name: "kept/name", Linkname: "kept/target",
			Size: 64, Mode: 0o640, Uid: 71, Gid: 72,
			Uname: "kept-user", Gname: "kept-group",
			ModTime: time.Unix(-17, 18), AccessTime: time.Unix(-73, 74),
			ChangeTime: time.Unix(-75, 76), Devmajor: -1 << 43, Devminor: 1 << 44,
			PAXRecords: map[string]string{"comment": "kept"},
			Xattrs:     map[string]string{"user.test": "unchanged"},
			Format:     FormatPAX,
		}
	}
	var rows strings.Builder
	observe := func(info fs.FileInfo, flag byte) {
		t.Helper()
		got, want := header(flag), header(flag)
		fmt.Fprintf(&rows, "%d %d", platform, flag)
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			want.Uid = int(st.Uid)
			want.Gid = int(st.Gid)
			raw := uint64(st.Rdev)
			fmt.Fprintf(&rows, " %d %d %d", st.Uid, st.Gid, raw)
			if flag == TypeChar || flag == TypeBlock {
				switch platform {
				case 0:
					want.Devmajor = int64(raw/256%4096 + (raw/(1<<44))*(1<<12))
					want.Devminor = int64(raw%256 + (raw/(1<<20)%(1<<24))*256)
				case 1:
					want.Devmajor = int64(raw / (1 << 24) % 256)
					want.Devminor = int64(raw % (1 << 24))
				}
			}
			var times [3]unixInstant
			for i := range times {
				sec, nsec := fields(st, i)
				times[i] = unixInstant{sec.Int(), nsec.Int()}
				fmt.Fprintf(&rows, " %d %d", times[i].sec, times[i].nsec)
			}
			want.AccessTime = time.Unix(times[0].sec, times[0].nsec)
			want.ChangeTime = time.Unix(times[2].sec, times[2].nsec)
		}
		if err := statUnix(info, &got, false); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("statUnix(%#v, flag %c) returned error %v and %#v, want %#v", info.Sys(), flag, err, got, want)
		}
		fmt.Fprintf(&rows, "|%d %d %d %d %d %d %d %d %d\n", got.Uid, got.Gid,
			got.AccessTime.Unix(), got.AccessTime.Nanosecond(), got.ChangeTime.Unix(), got.ChangeTime.Nanosecond(),
			got.Devmajor, got.Devminor, got.Typeflag)
	}
	synthetic := func(flag byte, ids [2]uint32, times [3]unixInstant, raw uint64) {
		t.Helper()
		st := syscall.Stat_t{Uid: ids[0], Gid: ids[1]}
		device := reflect.ValueOf(&st.Rdev).Elem()
		switch platform {
		case 0:
			device.SetUint(raw)
		case 1:
			device.SetInt(int64(int32(raw)))
		}
		for i, moment := range times {
			sec, nsec := fields(&st, i)
			if sec.OverflowInt(moment.sec) || nsec.OverflowInt(moment.nsec) {
				t.Fatalf("fixture %v does not fit %s/%s", moment, runtime.GOOS, runtime.GOARCH)
			}
			sec.SetInt(moment.sec)
			nsec.SetInt(moment.nsec)
		}
		observe(statUnixInfo{system: &st}, flag)
	}
	flags := [...]byte{TypeReg, TypeDir, TypeSymlink}
	for _, flag := range flags {
		for _, other := range []any{nil, "not a stat", syscall.Stat_t{}} {
			observe(statUnixInfo{system: other}, flag)
		}
		for _, sample := range []int64{0, 1, 1<<31 - 1, 1<<32 - 1} {
			synthetic(flag, [2]uint32{uint32(sample), ^uint32(sample)},
				[3]unixInstant{{-sample, 999999999}, {sample + 1, 0}, {sample, 1}}, 0)
		}
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "ordinary-file")
	link := filepath.Join(dir, "link")
	if err := os.WriteFile(path, []byte("tar"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{path, dir, link} {
		info, err := os.Lstat(name)
		if err != nil {
			t.Fatal(err)
		}
		observe(info, flags[i])
	}
	sampleFlags := flags[:]
	if platform != 2 {
		sampleFlags = append(sampleFlags, TypeChar, TypeBlock)
		for _, flag := range []byte{TypeChar, TypeBlock} {
			for _, raw := range []uint64{0, 0x7f0012ff, 0xab89ef7112345678, ^uint64(0)} {
				synthetic(flag, [2]uint32{29, 33}, [3]unixInstant{{-24, 5}, {6, 9}, {32, 0}}, raw)
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 16800 {
			var times [3]unixInstant
			for i := range times {
				times[i] = unixInstant{int64(random.Uint64N(1<<41)) - 1<<40, random.Int64N(1e9)}
			}
			synthetic(sampleFlags[random.IntN(len(sampleFlags))], [2]uint32{random.Uint32(), random.Uint32()}, times, random.Uint64())
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_TAR_STAT_UNIX"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
