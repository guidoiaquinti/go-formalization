package tar

import (
	"io/fs"
	"os"
	"reflect"
	"syscall"
	"testing"
)

type reviewUnixStatInfo struct {
	fs.FileInfo
	system any
}

func (info reviewUnixStatInfo) Sys() any { return info.system }

func TestGoLeanReviewUnixStatHook(t *testing.T) {
	if sysStat == nil || reflect.ValueOf(sysStat).Pointer() != reflect.ValueOf(statUnix).Pointer() {
		t.Fatal("package did not install statUnix")
	}
	info, err := os.Stat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	header := Header{Typeflag: TypeDir, Uid: 41, Gid: 42, Uname: "prior-user", Gname: "prior-group"}
	if err := sysStat(reviewUnixStatInfo{info, &syscall.Stat_t{Uid: 105, Gid: 106}}, &header, false); err != nil {
		t.Fatal(err)
	}
	if header.Typeflag != TypeDir || header.Uid != 105 || header.Gid != 106 ||
		header.AccessTime.Unix() != 0 || header.ChangeTime.Unix() != 0 ||
		header.Uname != "prior-user" || header.Gname != "prior-group" {
		t.Fatalf("installed hook produced unexpected header: %+v", header)
	}
}
