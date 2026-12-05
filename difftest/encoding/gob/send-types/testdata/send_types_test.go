package gob

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type senderAlias int64
type senderSmall struct{ Value int64 }
type senderNested struct{ Inner senderSmall }
type senderExternal struct{ Value byte }

func (s senderExternal) GobEncode() ([]byte, error) { return []byte{s.Value}, nil }

type senderSink struct {
	frames   [][]byte
	accepted bytes.Buffer
	err      error
}

func (s *senderSink) Write(data []byte) (int, error) {
	s.frames = append(s.frames, bytes.Clone(data))
	if s.err != nil {
		err := s.err
		s.err = nil
		return 0, err
	}
	return s.accepted.Write(data)
}

func senderFlag(b bool) int {
	if b {
		return 1
	}
	return 0
}
func senderUint(n uint64) []byte {
	if n < 128 {
		return []byte{byte(n)}
	}
	var word [8]byte
	binary.BigEndian.PutUint64(word[:], n)
	tail := bytes.TrimLeft(word[:], "\x00")
	return append([]byte{byte(-len(tail))}, tail...)
}
func senderReadUint(data []byte) (uint64, int) {
	if data[0] < 128 {
		return uint64(data[0]), 1
	}
	n := 256 - int(data[0])
	var word [8]byte
	copy(word[8-n:], data[1:1+n])
	return binary.BigEndian.Uint64(word[:]), n + 1
}

func TestGoLeanGobSendTypes(t *testing.T) {
	f, err := os.Create(os.Getenv("GOLEAN_GOB_SEND_TYPES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows := bufio.NewWriter(f)
	decline := errors.New("descriptor sink rejected first frame")
	cases := []struct {
		rt        reflect.Type
		described bool
		children  []reflect.Type
	}{
		{reflect.TypeFor[int64](), false, nil},
		{reflect.TypeFor[senderAlias](), false, nil},
		{reflect.TypeFor[[]byte](), false, nil},
		{reflect.TypeFor[[2]int64](), true, nil},
		{reflect.TypeFor[[]int64](), true, nil},
		{reflect.TypeFor[map[int64]bool](), true, nil},
		{reflect.TypeFor[senderSmall](), true, nil},
		{reflect.TypeFor[senderNested](), true, []reflect.Type{reflect.TypeFor[senderSmall]()}},
		{reflect.TypeFor[senderExternal](), true, nil},
	}
	idFor := func(rt reflect.Type) typeId {
		info, err := getTypeInfo(userType(rt))
		if err != nil {
			t.Fatal(err)
		}
		return info.id
	}
	for _, c := range cases {
		for _, pointer := range []bool{false, true} {
			user := c.rt
			if pointer {
				user = reflect.PointerTo(user)
			}
			ut := userType(user)
			id := idFor(user)
			var childIDs []typeId
			for _, child := range c.children {
				childIDs = append(childIDs, idFor(child))
			}
			expectedTypes := append([]reflect.Type{c.rt}, c.children...)
			for op := range 3 {
				if op == 0 && !c.described {
					continue
				}
				for _, reject := range []bool{false, true} {
					sink := new(senderSink)
					enc := NewEncoder(sink)
					b := new(encBuffer)
					b.Write(make([]byte, 9))
					state := enc.newEncoderState(b)
					known := false
					outputs := make([]string, 0, 3)
					for phase := range 3 {
						var attempted []typeId
						fail := false
						start := len(sink.frames)
						enc.err = nil
						if phase == 0 && reject {
							sink.err = decline
						}
						if c.described && !known {
							attempted = []typeId{id}
							fail = phase == 0 && reject
							if !fail {
								attempted = append(attempted, childIDs...)
								known = true
							}
						} else if op == 2 && !c.described {
							known = true
						}
						var sent bool
						switch op {
						case 0:
							sent = enc.sendActualType(sink, state, ut, ut.base)
						case 1:
							sent = enc.sendType(sink, state, user)
						case 2:
							enc.sendTypeDescriptor(sink, state, ut)
						}
						actualFrames := sink.frames[start:]
						if op != 2 && sent != (len(attempted) > 0 && !fail) ||
							len(actualFrames) != len(attempted) || (enc.err == decline) != fail ||
							enc.err != nil && enc.err != decline || !bytes.Equal(b.Bytes(), make([]byte, 9)) {
							t.Fatalf("%v op %d phase %d: unexpected send=%t frames=%d error=%v", user, op, phase, sent, len(actualFrames), enc.err)
						}
						wantID := typeId(0)
						if known {
							wantID = id
						}
						if enc.sent[c.rt] != wantID {
							t.Fatal("base type ID cache disagrees")
						}
						if pointer && op != 2 && c.described && enc.sent[user] != wantID {
							t.Fatal("user type ID cache disagrees")
						}
						parts := make([]string, len(attempted))
						for i, wantID := range attempted {
							frame := actualFrames[i]
							length, width := senderReadUint(frame)
							encoded, idWidth := senderReadUint(frame[width:])
							if length != uint64(len(frame)-width) || encoded != uint64(2*int64(wantID)-1) ||
								!bytes.Equal(frame[:width], senderUint(length)) ||
								!bytes.Equal(frame[width:width+idWidth], senderUint(encoded)) {
								t.Fatalf("descriptor %v has invalid framing or type ID", user)
							}
							parts[i] = strconv.Itoa(int(wantID))
						}
						b.Write([]byte{9})
						enc.sendTypeId(state, ut)
						want := append(make([]byte, 9), 9)
						want = append(want, senderUint(uint64(wantID)*2)...)
						if !bytes.Equal(b.Bytes(), want) {
							t.Fatalf("sendTypeId appended %x want %x", b.Bytes(), want)
						}
						outputs = append(outputs, fmt.Sprintf("%s:%t:%t:%x", strings.Join(parts, ","), known, fail, b.Bytes()[9:]))
						b.Reset()
						b.Write(make([]byte, 9))
					}
					if c.described {
						check := NewDecoder(bytes.NewReader(sink.accepted.Bytes()))
						if got := check.decodeTypeSequence(false); got != -1 || check.err != io.ErrUnexpectedEOF ||
							len(check.wireType) != len(expectedTypes) {
							t.Fatalf("descriptors not accepted by pinned decoder: %v", check.err)
						}
						for _, rt := range expectedTypes {
							wire := check.wireType[idFor(rt)]
							good := false
							switch rt {
							case reflect.TypeFor[senderExternal]():
								good = wire != nil && wire.GobEncoderT != nil
							default:
								if wire != nil {
									switch rt.Kind() {
									case reflect.Array:
										good = wire.ArrayT != nil && wire.ArrayT.Len == rt.Len()
									case reflect.Slice:
										good = wire.SliceT != nil
									case reflect.Map:
										good = wire.MapT != nil
									case reflect.Struct:
										good = wire.StructT != nil && len(wire.StructT.Field) == rt.NumField()
									}
								}
							}
							if !good {
								t.Fatalf("descriptor shape for %v differs", rt)
							}
						}
					} else if sink.accepted.Len() != 0 {
						t.Fatal("builtin emitted a descriptor")
					}
					enc.freeEncoderState(state)
					fmt.Fprintf(rows, "%d %d %d %d", op, id, senderFlag(c.described), senderFlag(reject))
					for _, child := range childIDs {
						fmt.Fprintf(rows, " %d", child)
					}
					fmt.Fprintf(rows, "|%s\n", strings.Join(outputs, "|"))
				}
			}
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
