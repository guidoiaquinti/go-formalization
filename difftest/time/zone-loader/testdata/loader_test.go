package time_test

import (
	"encoding/binary"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"
)

func tzFixture(offset uint32) string {
	data := make([]byte, 52)
	copy(data, "TZif")
	binary.BigEndian.PutUint32(data[36:], 1)
	binary.BigEndian.PutUint32(data[40:], 2)
	binary.BigEndian.PutUint32(data[44:], offset)
	copy(data[50:], "Z\x00")
	return string(data)
}

func TestGoLeanZoneLoader(t *testing.T) {
	stream, err := os.Open(os.Getenv("GOLEAN_TIME_ZONE_LOADER"))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	root := t.TempDir()
	t.Setenv("ZONEINFO", "")
	const fixtureName = "GoLeanRegion/UniqueZone"
	const shippedName = "Etc/UTC"
	var dirs [3][4]string
	for source := range dirs {
		for code := 1; code <= 3; code++ {
			dir := filepath.Join(root, fmt.Sprintf("%d-%d", source, code))
			dirs[source][code] = dir
			for _, name := range []string{fixtureName, shippedName} {
				path := filepath.Join(dir, name)
				if code == 2 {
					if err := os.MkdirAll(path, 0700); err != nil {
						t.Fatal(err)
					}
					continue
				}
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				data := "not a timezone"
				if code == 3 {
					data = tzFixture(uint32((source + 1) * 101))
				}
				if err := os.WriteFile(path, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	dec := gob.NewDecoder(stream)
	sentinel := errors.New("embedded timezone fixture")
	for i := 0; ; i++ {
		var c struct {
			Mode, Env, First, Second, Embedded int
			Name, Want                         string
		}
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d pinned Go rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var got string
		if c.Mode == 2 {
			previousCalls, incomingCalls := 0, 0
			var callback func(string) (string, error)
			if c.Embedded != 0 {
				callback = func(name string) (string, error) {
					if name != c.Name {
						t.Fatalf("callback received %q, want %q", name, c.Name)
					}
					incomingCalls++
					return strconv.Itoa(c.Embedded), sentinel
				}
			}
			text, err := time.GoLeanRegisterZoneSource(callback, func(string) (string, error) {
				previousCalls++
				return "17", nil
			}, c.Name)
			if previousCalls != 0 || c.Embedded != 0 && (incomingCalls != 1 || err != sentinel) {
				t.Fatalf("registration called old callback or changed new result, err %v", err)
			}
			got = text
			if c.Embedded == 0 && err == nil && incomingCalls == 0 && text == "" {
				got = "0"
			}
		} else {
			if err := os.Setenv("ZONEINFO", dirs[0][c.Env]); err != nil {
				t.Fatal(err)
			}
			var sources []string
			if c.First != 0 {
				sources = append(sources, dirs[1][c.First])
			}
			if c.Second != 0 {
				sources = append(sources, dirs[2][c.Second])
			}
			var callback func(string) (string, error)
			if c.Embedded != 0 {
				callback = func(name string) (string, error) {
					if name != c.Name {
						t.Fatalf("embedded source received %q, want %q", name, c.Name)
					}
					switch c.Embedded {
					case 1:
						return "malformed timezone", nil
					case 2:
						return "", sentinel
					case 3:
						return tzFixture(404), nil
					default:
						return "", syscall.ENOENT
					}
				}
			}
			found, err := time.GoLeanLoadZone(c.Mode == 1, c.Name, sources, callback)
			switch {
			case found == time.UTC && err == nil:
				got = "utc"
			case found == time.Local && err == nil:
				got = "local"
			case found != nil && err == nil:
				label, offset := time.Unix(0, 0).In(found).Zone()
				if found.String() != c.Name || label != "Z" && c.Name != shippedName {
					t.Fatalf("unexpected loaded location %q abbreviation %q", found, label)
				}
				got = fmt.Sprintf("zone:%d", offset)
			case found == nil && err == sentinel:
				got = "embedded"
			case found == nil && err == syscall.EISDIR:
				got = "io"
			case found == nil && err != nil && err.Error() == "unknown time zone "+c.Name:
				got = "unknown"
			case found == nil:
				got = time.GoLeanZoneLoaderError(err)
			default:
				t.Fatalf("unexpected location and error %v, %v", found, err)
			}
		}
		if got != c.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, c, got, c.Want)
		}
	}
}
