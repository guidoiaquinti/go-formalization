package jpeg

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"os"
	"testing"
)

var decoderErrors = map[error]int{
	FormatError("multiple SOF markers"):                                    1,
	UnsupportedError("number of components"):                               2,
	io.ErrUnexpectedEOF:                                                    3,
	UnsupportedError("precision"):                                          4,
	FormatError("SOF has wrong length"):                                    5,
	FormatError("repeated component identifier"):                           6,
	FormatError("bad Tq value"):                                            7,
	FormatError("luma/chroma subsampling ratio"):                           8,
	errUnsupportedSubsamplingRatio:                                         9,
	FormatError("missing SOI marker"):                                      10,
	FormatError("short segment length"):                                    11,
	FormatError("unknown marker"):                                          12,
	UnsupportedError("unknown marker"):                                     13,
	FormatError("missing SOS marker"):                                      14,
	FormatError("missing SOF marker"):                                      15,
	FormatError("SOS has wrong length"):                                    22,
	FormatError("SOS length inconsistent with number of components"):       24,
	FormatError("unknown component selector"):                              25,
	FormatError("repeated component selector"):                             26,
	FormatError("bad Td value"):                                            27,
	FormatError("bad Ta value"):                                            28,
	FormatError("total sampling factors too large"):                        29,
	FormatError("bad spectral selection bounds"):                           30,
	FormatError("progressive AC coefficients for more than one component"): 31,
	FormatError("bad successive approximation values"):                     32,
	errShortHuffmanData:                                                    33,
	errMissingFF00:                                                         34,
	FormatError("uninitialized Huffman table"):                             36,
	FormatError("bad Huffman code"):                                        37,
	UnsupportedError("excessive DC component"):                             38,
	FormatError("unexpected Huffman code"):                                 39,
	FormatError("too many coefficients"):                                   40,
	FormatError("bad RST marker"):                                          42,
	FormatError("DHT has wrong length"):                                    45,
	FormatError("bad Tc value"):                                            46,
	FormatError("bad Th value"):                                            47,
	FormatError("Huffman table has zero length"):                           48,
	FormatError("Huffman table has excessive length"):                      49,
	FormatError("bad Pq value"):                                            50,
	FormatError("DQT has wrong length"):                                    51,
	FormatError("DRI has wrong length"):                                    52,
	UnsupportedError("unknown color model: 4-component JPEG doesn't have Adobe APP14 metadata"): 53,
}

func describeJPEG(img image.Image, err error) string {
	if err != nil {
		if code, ok := decoderErrors[err]; ok && img == nil {
			return fmt.Sprintf("error:%d", code)
		}
		return fmt.Sprintf("unexpected %T %v", img, err)
	}
	if img == nil {
		return "config"
	}
	b := img.Bounds()
	switch p := img.(type) {
	case *image.Gray:
		return fmt.Sprintf("1:%d:%d:0:%x", b.Dx(), b.Dy(), p.Pix)
	case *image.YCbCr:
		return fmt.Sprintf("2:%d:%d:%d:%x:%x:%x", b.Dx(), b.Dy(), p.SubsampleRatio, p.Y, p.Cb, p.Cr)
	case *image.RGBA:
		return fmt.Sprintf("3:%d:%d:0:%x", b.Dx(), b.Dy(), p.Pix)
	case *image.CMYK:
		return fmt.Sprintf("4:%d:%d:0:%x", b.Dx(), b.Dy(), p.Pix)
	default:
		return fmt.Sprintf("unexpected image %T", img)
	}
}

func TestGoLeanJPEGDecode(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JPEG_DECODE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	var cases []struct {
		Config int
		Data   []byte
		Want   string
	}
	batch := json.NewDecoder(file)
	total := 0
	for {
		if err := batch.Decode(&cases); err == io.EOF {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		for i, tc := range cases {
			var d decoder
			img, err := d.decode(bytes.NewReader(tc.Data), tc.Config == 1)
			if got := describeJPEG(img, err); got != tc.Want {
				t.Fatalf("case %d (config %d, input %x): Go %s, Lean %s", total+i, tc.Config, tc.Data, got, tc.Want)
			}
			if tc.Config == 0 {
				img, err = Decode(bytes.NewReader(tc.Data))
				if got := describeJPEG(img, err); got != tc.Want {
					t.Fatalf("case %d public Decode: Go %s, Lean %s", total+i, got, tc.Want)
				}
			}
		}
		total += len(cases)
	}
}
