package tar

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

type installedUnixStatInfo struct {
	fs.FileInfo
	system any
}

func (info installedUnixStatInfo) Sys() any          { return info.system }
func (installedUnixStatInfo) Uname() (string, error) { return "fixture-user", nil }
func (installedUnixStatInfo) Gname() (string, error) { return "fixture-group", nil }

func TestGoLeanStatUnixInit(t *testing.T) {
	if sysStat == nil || reflect.ValueOf(sysStat).Pointer() != reflect.ValueOf(statUnix).Pointer() {
		t.Fatal("package initialization did not install statUnix")
	}
	names := [3]string{"Atim", "Mtim", "Ctim"}
	switch runtime.GOOS {
	case "darwin", "freebsd", "netbsd":
		names = [3]string{"Atimespec", "Mtimespec", "Ctimespec"}
	}
	var rows strings.Builder
	observe := func(info fs.FileInfo, system any, flag byte) {
		t.Helper()
		wrapped := installedUnixStatInfo{FileInfo: info, system: system}
		header, err := FileInfoHeader(wrapped, "link-target")
		if err != nil {
			t.Fatal(err)
		}
		if header.Typeflag != flag || header.Uname != "fixture-user" || header.Gname != "fixture-group" {
			t.Fatalf("ordinary header fields changed: %#v", header)
		}
		uid, gid := 0, 0
		var access, change time.Time
		fmt.Fprint(&rows, flag)
		if st, ok := system.(*syscall.Stat_t); ok {
			uid, gid = int(st.Uid), int(st.Gid)
			fmt.Fprintf(&rows, " %d %d", uid, gid)
			raw := reflect.ValueOf(st).Elem()
			for i, name := range names {
				ts := raw.FieldByName(name)
				if !ts.IsValid() {
					t.Fatalf("missing timestamp field %s", name)
				}
				sec, nsec := ts.FieldByName("Sec").Int(), ts.FieldByName("Nsec").Int()
				fmt.Fprintf(&rows, " %d %d", sec, nsec)
				switch i {
				case 0:
					access = time.Unix(sec, nsec)
				case 2:
					change = time.Unix(sec, nsec)
				}
			}
		}
		if header.Uid != uid || header.Gid != gid || !header.AccessTime.Equal(access) || !header.ChangeTime.Equal(change) {
			t.Fatalf("installed hook produced UID/GID %d/%d and times %v/%v, want %d/%d %v/%v",
				header.Uid, header.Gid, header.AccessTime, header.ChangeTime, uid, gid, access, change)
		}
		fmt.Fprintf(&rows, "|statUnix %d %d %d %d %d %d %d\n", header.Uid, header.Gid,
			header.AccessTime.Unix(), header.AccessTime.Nanosecond(), header.ChangeTime.Unix(),
			header.ChangeTime.Nanosecond(), header.Typeflag)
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
	for i, fixture := range []struct {
		path string
		flag byte
	}{
		{path, TypeReg}, {dir, TypeDir}, {link, TypeSymlink},
	} {
		info, err := os.Lstat(fixture.path)
		if err != nil {
			t.Fatal(err)
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			t.Fatalf("unexpected stat metadata %T", info.Sys())
		}
		observe(info, st, fixture.flag)
		distinct := *st
		distinct.Uid, distinct.Gid = uint32(2001+i), uint32(3001+i)
		observe(info, &distinct, fixture.flag)
		observe(info, nil, fixture.flag)
		observe(info, "not a stat", fixture.flag)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_TAR_STAT_UNIX_INIT"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
