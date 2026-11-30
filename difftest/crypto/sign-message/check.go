package main

import (
	"bufio"
	"bytes"
	"crypto"
	"errors"
	"fmt"
	"hash"
	"io"
	"log"
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

const (
	noFault = iota
	optionsPanic
	constructorPanic
	writePanic
	sumPanic
	signingPanic
	writeError
	signingError
	nilHasher
	faultCount
)

type fixture struct {
	direct      bool
	id          crypto.Hash
	fault       int
	msg, digest []byte
}

type observe struct {
	fixture
	trace  []string
	reader *bytes.Reader
	opts   *options
}

type options struct{ run *observe }

func (o *options) HashFunc() crypto.Hash {
	o.run.trace = append(o.run.trace, "options")
	if o.run.fault == optionsPanic {
		panic("options")
	}
	return o.run.id
}

type signer struct{ run *observe }

func (*signer) Public() crypto.PublicKey {
	panic("unexpected Public call")
}

func (s *signer) invoke(route string, reader io.Reader, data []byte, opts crypto.SignerOpts) ([]byte, error) {
	if reader != s.run.reader || opts != s.run.opts {
		log.Fatal("signing callback received changed reader or options identity")
	}
	s.run.trace = append(s.run.trace, route+":"+showBytes(data))
	if s.run.fault == signingPanic {
		panic("sign")
	}
	if s.run.fault == signingError {
		return []byte{77}, errors.New("sign")
	}
	return []byte{77}, nil
}

func (s *signer) Sign(reader io.Reader, data []byte, opts crypto.SignerOpts) ([]byte, error) {
	return s.invoke("sign", reader, data, opts)
}

type messageSigner struct{ *signer }

func (s *messageSigner) SignMessage(reader io.Reader, data []byte, opts crypto.SignerOpts) ([]byte, error) {
	return s.invoke("message", reader, data, opts)
}

type digest struct {
	hash.Hash
	run *observe
}

func (d *digest) Write(data []byte) (int, error) {
	d.run.trace = append(d.run.trace, "write:"+showBytes(data))
	switch d.run.fault {
	case writePanic:
		panic("write")
	case writeError:
		return 0, errors.New("write")
	default:
		return len(data), nil
	}
}

func (d *digest) Sum(prefix []byte) []byte {
	d.run.trace = append(d.run.trace, "sum")
	if prefix != nil {
		log.Fatal("digest callback received a nonnil prefix")
	}
	if d.run.fault == sumPanic {
		panic("sum")
	}
	return d.run.digest
}

func showBytes(data []byte) string {
	parts := make([]string, len(data))
	for i, value := range data {
		parts[i] = strconv.Itoa(int(value))
	}
	return strings.Join(parts, ",")
}

func native(c fixture) (result string) {
	run := &observe{fixture: c, reader: bytes.NewReader(nil)}
	run.opts = &options{run}
	var target crypto.Signer = &signer{run}
	if c.direct {
		target = &messageSigner{&signer{run}}
	}
	if c.id == crypto.MD4 {
		crypto.RegisterHash(c.id, func() hash.Hash {
			run.trace = append(run.trace, "constructor")
			switch c.fault {
			case constructorPanic:
				panic("constructor")
			case nilHasher:
				return nil
			default:
				return &digest{run: run}
			}
		})
	}
	defer func() {
		if issue := recover(); issue != nil {
			if _, ok := issue.(runtime.Error); ok && c.fault == nilHasher {
				result = "panic:nil hasher"
			} else {
				result = "panic:" + fmt.Sprint(issue)
			}
		}
		result = strings.Join(run.trace, ";") + "#" + result
	}()
	signature, err := crypto.SignMessage(target, run.reader, c.msg, run.opts)
	if err != nil {
		if c.id != 0 && c.id != crypto.MD4 && !c.direct {
			if fmt.Sprintf("%T", err) != "crypto.hashUnavailableError" || signature != nil {
				log.Fatalf("unexpected missing-hash result: %x, %T", signature, err)
			}
		}
		return "error:" + err.Error() + "|" + showBytes(signature)
	}
	return "signature|" + showBytes(signature)
}

func expected(c fixture) string {
	var trace []string
	var faults = map[string]int{"options": optionsPanic, "constructor": constructorPanic, "write": writePanic, "sum": sumPanic}
	beforeSign := []string{"options"}
	route, data := "sign", c.msg
	switch {
	case c.direct:
		beforeSign, route = nil, "message"
	case c.id == crypto.MD4:
		beforeSign = append(beforeSign, "constructor", "write", "sum")
		data = c.digest
	}
	for _, event := range beforeSign {
		if event == "write" && c.fault == nilHasher {
			return strings.Join(trace, ";") + "#panic:nil hasher"
		}
		label := event
		if event == "write" {
			label += ":" + showBytes(c.msg)
		}
		trace = append(trace, label)
		if c.fault == faults[event] {
			return strings.Join(trace, ";") + "#panic:" + event
		}
	}
	if !c.direct && c.id != 0 && c.id != crypto.MD4 {
		label := "unknown hash value " + strconv.FormatInt(int64(int(c.id)), 10)
		if c.id == crypto.MLDSAMu {
			label = "ML-DSA μ message representative"
		}
		return "options#error:crypto: requested hash function unavailable: " + label + "|"
	}
	trace = append(trace, route+":"+showBytes(data))
	result := "signature|77"
	switch c.fault {
	case signingPanic:
		result = "panic:sign"
	case signingError:
		result = "error:sign|77"
	}
	return strings.Join(trace, ";") + "#" + result
}

func main() {
	missing := []crypto.Hash{crypto.MLDSAMu, 21, ^crypto.Hash(0), crypto.Hash(1) << (strconv.IntSize - 1)}
	ids := append([]crypto.Hash{0, crypto.MD4}, missing...)
	var cases []fixture
	for _, direct := range []bool{false, true} {
		for _, id := range ids {
			for fault := range faultCount {
				cases = append(cases, fixture{direct, id, fault, []byte{0, 255, 17}, []byte{34, 23}})
			}
		}
	}
	for id := range 21 {
		cases = append(cases, fixture{direct: true, id: crypto.Hash(id)})
	}
	boundaries := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			id := ids[random.Intn(len(ids))]
			if i%5 == 0 {
				id = max(21, crypto.Hash(random.Uint64()))
			}
			msg, hashed := make([]byte, random.Intn(17)), make([]byte, random.Intn(17))
			random.Read(msg)
			random.Read(hashed)
			cases = append(cases, fixture{random.Intn(2) == 0, id, random.Intn(faultCount), msg, hashed})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		direct, linked := 0, 0
		if c.direct {
			direct = 1
		}
		if c.id == crypto.MD4 {
			linked = 1
		}
		fmt.Fprint(&input, strconv.IntSize, " ", direct, " ", linked, " ", uint(c.id), " ", c.fault, " ", len(c.msg))
		for _, data := range [][]byte{c.msg, c.digest} {
			for _, value := range data {
				fmt.Fprint(&input, " ", value)
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-hash-unavailable-ids")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	idsFile := bufio.NewWriter(file)
	for i, lean := range check.LeanRows("godiff-crypto-sign-message", len(cases), &input) {
		c := cases[i]
		want := expected(c)
		wantFormat := "crypto: requested hash function unavailable: " + c.id.String()
		if got := native(c); got != want || lean != want+"#"+wantFormat {
			log.Fatalf("case %+v: Go %q, Lean %q, want %q", c, got, lean, want)
		}
		_, err := fmt.Fprintln(idsFile, uint(c.id))
		must(err)
	}
	must(idsFile.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_HASH_UNAVAILABLE_IDS", file.Name()))
	must(check.TestInPackage("crypto", "TestGoLeanHashUnavailableError",
		"difftest/crypto/sign-message/testdata/unavailable_test.go"))
	fmt.Printf("%d signing routes agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
