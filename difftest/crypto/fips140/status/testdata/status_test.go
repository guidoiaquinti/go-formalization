package fips140_test

import (
	"bytes"
	"crypto/fips140"
	fipsinternal "crypto/internal/fips140"
	"crypto/internal/fips140/check"
	"crypto/internal/fips140/drbg"
	"crypto/internal/fips140/sha256"
	"crypto/internal/fips140/sha3"
	"crypto/internal/fips140/sha512"
	"crypto/internal/fips140only"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	publicSHA3 "crypto/sha3"
	"encoding/gob"
	"fmt"
	"hash"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
)

type fipsStatusFixture struct {
	Digest, Reader, Verified int
	Want                     string
}

type statusWrappedHash struct{ hash.Hash }
type statusWrappedReader struct{ io.Reader }

func statusBit(value bool) string {
	if value {
		return "1"
	}
	return "0"
}

func statusEnabled(verified bool) (value string) {
	previous := check.Verified
	check.Verified = verified
	defer func() {
		check.Verified = previous
		if issue := recover(); issue != nil {
			value = fmt.Sprint(issue)
		}
	}()
	return statusBit(fips140.Enabled())
}

func TestGoLeanFIPSStatus(t *testing.T) {
	if os.Getenv("GOLEAN_FIPS_CHILD") != "1" {
		executable, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		run := func(mode string) ([]byte, error) {
			child := exec.Command(executable, "-test.run", "^TestGoLeanFIPSStatus$", "-test.v")
			child.Env = append(os.Environ(), "GODEBUG=fips140="+mode, "GOLEAN_FIPS_CHILD=1")
			return child.CombinedOutput()
		}
		mode := os.Getenv("GOLEAN_FIPS_MODE")
		output, err := run(mode)
		if err != nil {
			t.Fatalf("startup-mode check failed: %v\n%s", err, output)
		}
		if debugOutput := bytes.Contains(output, []byte("FIPS 140-3 self-test passed:")); debugOutput != (mode == "debug") {
			t.Fatalf("unexpected self-test logging in startup mode %q", mode)
		}
		if mode == "" {
			output, err := run("unrecognized-golean-mode")
			if err == nil || !bytes.Contains(output, []byte("fips140: unknown GODEBUG setting fips140=unrecognized-golean-mode")) {
				t.Fatalf("invalid startup mode got %v\n%s", err, output)
			}
		}
		t.Logf("child verified startup mode %q", mode)
		return
	}
	file, err := os.Open(os.Getenv("GOLEAN_FIPS_STATUS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	hashes := []hash.Hash{(*sha256.Digest)(nil), (*sha512.Digest)(nil), (*sha3.Digest)(nil),
		sha256.New(), sha512.New(), sha3.New256(), sha1.New(), md5.New(), nil,
		statusWrappedHash{sha256.New()}, &statusWrappedHash{sha256.New()}, publicSHA3.New256()}
	readers := []io.Reader{rand.Reader, nil, (*bytes.Reader)(nil), bytes.NewReader(nil), statusWrappedReader{rand.Reader}}
	if fips140.Enabled() != fipsinternal.Enabled {
		t.Fatal("startup integrity check or public status disagrees with internal mode")
	}
	platform := ""
	if err := fipsinternal.Supported(); err != nil {
		platform = err.Error()
	}
	for i := 0; ; i++ {
		var c fipsStatusFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d FIPS status observations at %q", i, os.Getenv("GODEBUG"))
				return
			}
			t.Fatal(err)
		}
		hash, reader := hashes[c.Digest], readers[c.Reader]
		got := strings.Join([]string{
			statusBit(fipsinternal.Enabled), statusEnabled(c.Verified != 0), statusBit(fips140.Enforced()),
			statusBit(fips140only.Enforced()), fipsinternal.Name(), fips140.Version(), fipsinternal.Version(), platform,
			statusBit(fips140only.ApprovedHash(hash)), statusBit(fips140only.ApprovedRandomReader(reader)),
			statusBit(drbg.IsDefaultReader(reader)),
		}, "|")
		if got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c, got, c.Want)
		}
	}
}
