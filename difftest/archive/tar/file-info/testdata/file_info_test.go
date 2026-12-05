package tar

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"strings"
	"testing"
	"time"
)

var (
	goLeanGroupError = errors.New("group lookup")
	goLeanUserError  = errors.New("user lookup")
	goLeanStatError  = errors.New("stat callback")
)

type goLeanInfo struct {
	name  string
	size  int64
	mode  fs.FileMode
	dir   bool
	t     time.Time
	sys   any
	trace *strings.Builder
}

func (f *goLeanInfo) Name() string       { f.trace.WriteByte('N'); return f.name }
func (f *goLeanInfo) Size() int64        { f.trace.WriteByte('Z'); return f.size }
func (f *goLeanInfo) Mode() fs.FileMode  { f.trace.WriteByte('M'); return f.mode }
func (f *goLeanInfo) IsDir() bool        { f.trace.WriteByte('D'); return f.dir }
func (f *goLeanInfo) ModTime() time.Time { f.trace.WriteByte('T'); return f.t }
func (f *goLeanInfo) Sys() any           { f.trace.WriteByte('S'); return f.sys }

type goLeanNamedInfo struct {
	*goLeanInfo
	mode int
}

func (f goLeanNamedInfo) Gname() (string, error) {
	f.trace.WriteByte('G')
	if f.mode == 2 {
		return "", goLeanGroupError
	}
	return "named group", nil
}

func (f goLeanNamedInfo) Uname() (string, error) {
	f.trace.WriteByte('U')
	if f.mode == 3 {
		return "", goLeanUserError
	}
	return "named user", nil
}

func TestGoLeanTarFileInfo(t *testing.T) {
	out, err := os.Create(os.Getenv("GOLEAN_TAR_FILE_INFO"))
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	writer := bufio.NewWriter(out)
	originalStat := sysStat
	defer func() { sysStat = originalStat }()
	infoText := func(f fs.FileInfo) string {
		return fmt.Sprintf("[%s]:%d:%d:%t:%d", f.Name(), f.Size(), f.Mode(), f.IsDir(), f.ModTime().Unix())
	}
	seconds := func(value time.Time) int64 {
		if value.IsZero() {
			return 0
		}
		return value.Unix()
	}
	userIndex := map[string]int{"": 0, "original user": 1, "named user": 3}
	groupIndex := map[string]int{"": 0, "original group": 2, "named group": 4}
	names := [...]string{"folder/note", "folder/other///", "", "/", "file"}
	add := func(nm int, size int64, rawMode int64, flag byte, modification int64,
		mode fs.FileMode, directory bool, source, nameMode, statMode, sysMode int) {
		file := Header{Name: names[nm], Size: size, Mode: rawMode, Typeflag: flag, ModTime: time.Unix(modification, 0)}
		info := file.FileInfo()
		if info.Sys() != &file {
			t.Fatal("Header.FileInfo detached the original header")
		}
		before := infoText(info)
		saved := file
		file = Header{Name: "new/value/", Size: size + 1, Typeflag: TypeDir, ModTime: time.Unix(modification+1, 0)}
		after := infoText(info)
		file = saved

		var trace strings.Builder
		fi := &goLeanInfo{name: names[nm], size: size, mode: mode, dir: directory,
			t: time.Unix(modification, 0), trace: &trace}
		if source == 1 {
			fi.name, fi.size, fi.mode, fi.dir, fi.t = info.Name(), info.Size(), info.Mode(), info.IsDir(), info.ModTime()
		}
		var copiedFrom *Header
		if sysMode != 0 {
			copiedFrom = &Header{Uid: 101, Gid: 202, Uname: "original user", Gname: "original group",
				Typeflag: flag, Linkname: "saved", AccessTime: time.Unix(-40, 0), ChangeTime: time.Unix(70, 0)}
			if source == 1 {
				file = *copiedFrom
				copiedFrom, _ = info.Sys().(*Header)
			}
			if sysMode >= 2 {
				copiedFrom.Xattrs, copiedFrom.PAXRecords = make(map[string]string), make(map[string]string)
			}
			if sysMode == 3 {
				copiedFrom.Xattrs["attribute"], copiedFrom.PAXRecords["record"] = "value", "value"
			}
			fi.sys = copiedFrom
		}
		var input fs.FileInfo = fi
		if source == 0 {
			input = nil
		} else if nameMode != 0 {
			input = goLeanNamedInfo{fi, nameMode}
		}

		sysStat = nil
		if statMode != 0 {
			sysStat = func(received fs.FileInfo, header *Header, doNameLookups bool) error {
				if received != input {
					t.Fatal("sysStat received a different FileInfo")
				}
				if doNameLookups {
					trace.WriteByte('L')
				} else {
					trace.WriteByte('H')
				}
				header.Devmajor = 17
				if statMode == 2 {
					return goLeanStatError
				}
				return nil
			}
		}
		header, err := FileInfoHeader(input, "link")
		status := "ok"
		switch err {
		case nil:
		case goLeanStatError:
			status = "stat"
		case goLeanGroupError:
			status = "group"
		case goLeanUserError:
			status = "user"
		default:
			switch {
			case err.Error() == "archive/tar: FileInfo is nil":
				status = "nil"
			case err.Error() == "archive/tar: sockets not supported":
				status = "socket"
			case strings.HasPrefix(err.Error(), "archive/tar: unknown file mode "):
				status = "mode"
			default:
				t.Fatal(err)
			}
		}
		text := "-"
		if header != nil {
			mapState := 0
			if copiedFrom != nil {
				mapState = 1
			}
			if header.Xattrs != nil || header.PAXRecords != nil {
				if header.Xattrs == nil || header.PAXRecords == nil {
					t.Fatal("FileInfoHeader copied only one metadata map")
				}
				mapState = 2
				if len(header.Xattrs) != 0 || len(header.PAXRecords) != 0 {
					if header.Xattrs["attribute"] != "value" || header.PAXRecords["record"] != "value" ||
						len(header.Xattrs) != 1 || len(header.PAXRecords) != 1 {
						t.Fatal("FileInfoHeader changed map contents")
					}
					mapState = 3
				}
				header.Xattrs["test"], header.PAXRecords["test"] = "copy", "copy"
				if copiedFrom.Xattrs["test"] != "" || copiedFrom.PAXRecords["test"] != "" {
					t.Fatal("FileInfoHeader aliases a metadata map")
				}
			}
			text = fmt.Sprintf("[%s]:%d:%d:%d:[%s]:%d:%d:%d:%d:%d:%d:%d:%d:%d", header.Name, header.Mode,
				header.Typeflag, header.Size, header.Linkname, seconds(header.ModTime), header.Uid, header.Gid,
				userIndex[header.Uname], groupIndex[header.Gname], seconds(header.AccessTime),
				seconds(header.ChangeTime), mapState, header.Devmajor)
		}
		dir := 0
		if directory {
			dir = 1
		}
		fmt.Fprintf(writer, "%d %d %d %d %d %d %d %d %d %d %d\t%s | %s | %s:%s:%s\n",
			nm, size, rawMode, flag, modification, mode, dir, source, nameMode, statMode, sysMode,
			before, after, status, trace.String(), text)
	}

	unixTypes := [...]int64{0, 010000, 020000, 040000, 060000, 0100000, 0120000, 0140000}
	flags := [...]byte{TypeReg, TypeLink, TypeSymlink, TypeChar, TypeBlock, TypeDir, TypeFifo, 0}
	fsTypes := [...]fs.FileMode{0, fs.ModeDir, fs.ModeSymlink, fs.ModeDevice,
		fs.ModeDevice | fs.ModeCharDevice, fs.ModeNamedPipe, fs.ModeSocket, fs.ModeIrregular,
		fs.ModeAppend, fs.ModeDir | fs.ModeSymlink, fs.ModeCharDevice}
	for source := range 3 {
		for flagIndex, flag := range flags {
			for i, mode := range fsTypes {
				for nameMode := range 4 {
					add(i%len(names), 327, unixTypes[flagIndex]|07777, flag, -200,
						mode|fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky|0753, mode.IsDir(), source,
						nameMode, i%3, (i+nameMode)%4)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for i := range 16800 {
			mode := fsTypes[random.IntN(len(fsTypes))] | fs.FileMode(random.IntN(512))
			mode |= fs.FileMode(random.IntN(32)) << 20 & (fs.ModeSetuid | fs.ModeSetgid | fs.ModeSticky)
			rawMode := unixTypes[random.IntN(len(unixTypes))] | int64(random.IntN(4096))
			dir := mode.IsDir()
			if i%10 == 0 {
				dir = !dir
			}
			add(random.IntN(len(names)), int64(random.IntN(1<<20)), rawMode, flags[random.IntN(len(flags))],
				int64(random.IntN(1<<20)-(1<<19)), mode, dir, i%3, random.IntN(4), random.IntN(3), random.IntN(4))
		}
	}
	if err := writer.Flush(); err != nil {
		t.Fatal(err)
	}
}
