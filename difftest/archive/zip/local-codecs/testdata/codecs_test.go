package zip

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"
)

type codecIdentity int

func (i codecIdentity) Read([]byte) (int, error)  { return int(i), nil }
func (i codecIdentity) Write([]byte) (int, error) { return int(i), nil }
func (codecIdentity) Close() error                { return nil }

func observeCodecPanic(call func() string) (result string) {
	defer func() {
		if p := recover(); p != nil {
			switch err := p.(type) {
			case *runtime.TypeAssertionError:
				result = "assert"
			case runtime.Error:
				if !strings.Contains(err.Error(), "nil pointer") {
					panic(p)
				}
				result = "nil"
			default:
				panic(p)
			}
		}
	}()
	return call()
}

func TestGoLeanLocalCodecs(t *testing.T) {
	type fixture struct {
		Receiver, Method, Peer, Local, Initial, Install, Global int
		Want                                                    string
	}
	f, err := os.Open(os.Getenv("GOLEAN_ZIP_LOCAL_CODECS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decoder := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c fixture
		if err := decoder.Decode(&c); err == io.EOF {
			t.Logf("%d pinned rows for all four ZIP codec declarations", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		method, peer := uint16(c.Method), uint16(c.Peer)
		calls := 0
		makeCompressor := func(n int) Compressor {
			if n == 0 {
				return nil
			}
			return func(io.Writer) (io.WriteCloser, error) {
				calls++
				return codecIdentity(n), nil
			}
		}
		makeDecompressor := func(n int) Decompressor {
			if n == 0 {
				return nil
			}
			return func(io.Reader) io.ReadCloser {
				calls++
				return codecIdentity(n)
			}
		}
		observeCompressor := func(cb Compressor) int {
			if cb == nil {
				return 0
			}
			handle, err := cb(nil)
			if err != nil {
				t.Fatal(err)
			}
			return int(handle.(codecIdentity))
		}
		observeDecompressor := func(cb Decompressor) int {
			if cb == nil {
				return 0
			}
			return int(cb(nil).(codecIdentity))
		}
		cell := func(present bool, identity int) string {
			if !present {
				return "absent"
			}
			return fmt.Sprintf("present:%d", identity)
		}
		var reader *Reader
		var writer *Writer
		if c.Receiver != 0 {
			reader, writer = &Reader{}, &Writer{}
			if c.Local != 0 {
				reader.decompressors = map[uint16]Decompressor{peer: makeDecompressor(5)}
				writer.compressors = map[uint16]Compressor{peer: makeCompressor(5)}
			}
			if c.Local == 2 {
				reader.decompressors[method] = makeDecompressor(c.Initial)
				writer.compressors[method] = makeCompressor(c.Initial)
			}
		}
		scoped := func() string {
			saved, present := compressors.Load(method)
			defer func() {
				if present {
					compressors.Store(method, saved)
				} else {
					compressors.Delete(method)
				}
			}()
			switch c.Global {
			case 0:
				compressors.Delete(method)
			case 1:
				compressors.Store(method, Compressor(nil))
			case 2:
				compressors.Store(method, makeCompressor(4))
			case 3:
				compressors.Store(method, "wrong type")
			}
			lookup := func(get func(uint16) Compressor) string {
				return observeCodecPanic(func() string {
					before := calls
					cb := get(method)
					if calls != before {
						t.Fatal("lookup invoked a registered callback")
					}
					return fmt.Sprintf("found:%d", observeCompressor(cb))
				})
			}
			pkg := lookup(compressor)
			prior := lookup(writer.compressor)
			r := observeCodecPanic(func() string {
				before := calls
				reader.RegisterDecompressor(method, makeDecompressor(c.Install))
				if calls != before || reader.decompressors == nil {
					t.Fatal("reader registration invoked a callback or omitted map allocation")
				}
				a, aOK := reader.decompressors[method]
				b, bOK := reader.decompressors[peer]
				return cell(aOK, observeDecompressor(a)) + ":" + cell(bOK, observeDecompressor(b))
			})
			w := observeCodecPanic(func() string {
				before := calls
				writer.RegisterCompressor(method, makeCompressor(c.Install))
				if calls != before || writer.compressors == nil {
					t.Fatal("writer registration invoked a callback or omitted map allocation")
				}
				a, aOK := writer.compressors[method]
				b, bOK := writer.compressors[peer]
				return cell(aOK, observeCompressor(a)) + ":" + cell(bOK, observeCompressor(b))
			})
			return strings.Join([]string{r, w, pkg, prior + ":" + lookup(writer.compressor)}, "|")
		}
		if got := scoped(); got != c.Want {
			t.Fatalf("row %d %+v: Go=%q Lean=%q", i, c, got, c.Want)
		}
	}
}
