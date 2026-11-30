package big

import (
	"bufio"
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"testing"
)

var goLeanScannerFault = errors.New("scripted exponent scanner fault")
var goLeanUnreadFault = errors.New("scripted unread fault")

type goLeanExponentScanner struct {
	input                           string
	position, reads, unreads, fault int
	failUnread                      bool
}

func (s *goLeanExponentScanner) ReadByte() (byte, error) {
	s.reads++
	if s.position == s.fault {
		return 0, goLeanScannerFault
	}
	if s.position == len(s.input) {
		return 0, io.EOF
	}
	b := s.input[s.position]
	s.position++
	return b, nil
}

func (s *goLeanExponentScanner) UnreadByte() error {
	s.unreads++
	if s.failUnread {
		return goLeanUnreadFault
	}
	s.position--
	return nil
}

func TestGoLeanExponentScanner(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_BIG_EXPONENT_SCANNER"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	dec := gob.NewDecoder(bufio.NewReader(file))
	for row := 0; ; row++ {
		var c struct {
			Rune, Binary, Separators, Fault, FailUnread int
			Input, Want                                 string
		}
		err := dec.Decode(&c)
		if errors.Is(err, io.EOF) && row > 0 {
			t.Logf("%d pinned scanner rows", row)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		s := goLeanExponentScanner{input: c.Input, fault: c.Fault, failUnread: c.FailUnread != 0}
		exp, base, err := scanExponent(&s, c.Binary != 0, c.Separators != 0)
		code := 0
		switch err {
		case nil:
		case errNoDigits:
			code = 1
		case errInvalSep:
			code = 2
		case goLeanScannerFault:
			code = 4
		default:
			e, ok := err.(*strconv.NumError)
			if !ok || e.Err != strconv.ErrRange || e.Func != "ParseInt" {
				t.Fatalf("row %d: unexpected diagnostic %v", row, err)
			}
			code = 3
		}
		got := fmt.Sprintf("%d:%d:%d:%d:%d:%d|%t", exp, base, code, s.position, s.reads, s.unreads, ratTok(rune(c.Rune)))
		if got != c.Want {
			t.Fatalf("row %d %+v: got %q", row, c, got)
		}
	}
}
