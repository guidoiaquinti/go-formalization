package main

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type namedChannelItem int
type namedReflectChannel[T any] chan T
type hiddenChannelField[T any] struct{ value T }

type channelProfile struct {
	kind, capacity, length, direction, payload, shape int
	named, nil, closed, hidden                        bool
}

type channelFixture struct {
	value, send reflect.Value
	element     reflect.Type
	drain       func() string
}

func channelValue[T ~int](p channelProfile) channelFixture {
	var queue chan T
	if !p.nil {
		queue = make(chan T, p.capacity)
		for i := range p.length {
			queue <- T(i + 1)
		}
		if p.closed {
			close(queue)
		}
	}
	var v reflect.Value
	switch p.direction {
	case 1:
		r := (<-chan T)(queue)
		v = reflect.ValueOf(r)
		if p.hidden {
			v = reflect.ValueOf(&hiddenChannelField[<-chan T]{r}).Elem().Field(0)
		}
	case 2:
		s := (chan<- T)(queue)
		v = reflect.ValueOf(s)
		if p.hidden {
			v = reflect.ValueOf(&hiddenChannelField[chan<- T]{s}).Elem().Field(0)
		}
	default:
		if p.named {
			c := namedReflectChannel[T](queue)
			v = reflect.ValueOf(c)
			if p.hidden {
				v = reflect.ValueOf(&hiddenChannelField[namedReflectChannel[T]]{c}).Elem().Field(0)
			}
		} else {
			v = reflect.ValueOf(queue)
			if p.hidden {
				v = reflect.ValueOf(&hiddenChannelField[chan T]{queue}).Elem().Field(0)
			}
		}
	}
	send := reflect.ValueOf(T(70))
	switch p.payload {
	case 1:
		send = reflect.ValueOf(&hiddenChannelField[T]{T(70)}).Elem().Field(0)
	case 2:
		send = reflect.ValueOf("wrong")
	case 3:
		send = reflect.Value{}
	}
	return channelFixture{v, send, reflect.TypeFor[T](), func() string {
		var data []string
		for {
			select {
			case x, ok := <-queue:
				if !ok {
					return "true:" + strings.Join(data, ".")
				}
				data = append(data, strconv.FormatInt(int64(x), 10))
			default:
				return "false:" + strings.Join(data, ".")
			}
		}
	}}
}

func makeChannel(p channelProfile) channelFixture {
	switch p.kind {
	case 0:
		return channelFixture{send: reflect.Value{}, drain: func() string { return "false:" }}
	case 1:
		return channelFixture{value: reflect.ValueOf(true), send: reflect.ValueOf(70), drain: func() string { return "false:" }}
	default:
		if p.named {
			return channelValue[namedChannelItem](p)
		}
		return channelValue[int](p)
	}
}

func channelCapture(method string, kind int, fn func() string) (result string) {
	defer func() {
		switch x := recover().(type) {
		case nil:
		case *reflect.ValueError:
			if int(x.Kind) != kind && x.Kind != reflect.Invalid {
				panic(x)
			}
			if x.Method != "reflect.Value."+method && !(method == "Select" && x.Method == "unknown method") {
				panic(x)
			}
			result = fmt.Sprintf("!kind%d", x.Kind)
		case error:
			switch x.Error() {
			case "send on closed channel":
				result = "!send-closed"
			case "close of closed channel":
				result = "!close-closed"
			case "close of nil channel":
				result = "!close-nil"
			default:
				panic(x)
			}
		case string:
			switch x {
			case "reflect: recv on send-only channel":
				result = "!recv-direction"
			case "reflect: send on recv-only channel":
				result = "!send-direction"
			case "reflect: close of receive-only channel":
				result = "!close-direction"
			case "reflect.Select: SendDir case using recv-only channel":
				result = "!select-send-dir"
			case "reflect.Select: RecvDir case using send-only channel":
				result = "!select-recv-dir"
			case "reflect.Select: SendDir case missing Send value":
				result = "!missing-send"
			case "reflect.Select: multiple default cases":
				result = "!duplicate-default"
			case "reflect.Select: invalid Dir":
				result = "!invalid-dir"
			case "reflect.Select: RecvDir case has Send value":
				result = "!recv-send-field"
			case "reflect.Select: default case has Chan value":
				result = "!default-chan"
			default:
				if strings.HasSuffix(x, " using value obtained using unexported field") {
					result = "!readonly"
				} else if (strings.HasPrefix(x, "reflect.Value.Send: value of type ") || strings.HasPrefix(x, "reflect.Select: value of type ")) &&
					strings.Contains(x, " is not assignable to type ") {
					result = "!type"
				} else {
					panic(x)
				}
			}
		default:
			panic(x)
		}
	}()
	return fn()
}

func receiveText(f channelFixture, v reflect.Value, ok bool) string {
	if !v.IsValid() {
		if ok {
			panic("invalid receive value reported success")
		}
		return "-:false"
	}
	if v.Type() != f.element || v.CanAddr() || !v.CanInterface() {
		panic("unexpected receive descriptor")
	}
	return fmt.Sprintf("%d:%t", v.Int(), ok)
}

func observeChannel(p channelProfile) string {
	run := func(name string, fn func(channelFixture) string) string {
		f := makeChannel(p)
		out := channelCapture(name, p.kind, func() string { return fn(f) })
		return out + ":" + f.drain()
	}
	canWaitRecv := p.kind == 18 && !p.hidden && p.direction != 2 && (p.nil || p.length == 0 && !p.closed)
	canWaitSend := p.kind == 18 && !p.hidden && p.direction != 1 && p.payload == 0 && (p.nil || p.length == p.capacity && !p.closed)
	recv := run("Recv", func(f channelFixture) string {
		if canWaitRecv {
			return "skip"
		}
		v, ok := f.value.Recv()
		return receiveText(f, v, ok)
	})
	tryRecv := run("TryRecv", func(f channelFixture) string {
		v, ok := f.value.TryRecv()
		return receiveText(f, v, ok)
	})
	send := run("Send", func(f channelFixture) string {
		if canWaitSend {
			return "skip"
		}
		f.value.Send(f.send)
		return "ok"
	})
	trySend := run("TrySend", func(f channelFixture) string { return strconv.FormatBool(f.value.TrySend(f.send)) })
	closeResult := run("Close", func(f channelFixture) string { f.value.Close(); return "ok" })
	selected := run("Select", func(f channelFixture) string {
		d := reflect.SelectCase{Dir: reflect.SelectDefault}
		s := reflect.SelectCase{Dir: reflect.SelectSend, Chan: f.value, Send: f.send}
		r := reflect.SelectCase{Dir: reflect.SelectRecv, Chan: f.value}
		var cases []reflect.SelectCase
		switch p.shape {
		case 0:
			cases = []reflect.SelectCase{r, d}
		case 1:
			cases = []reflect.SelectCase{s, d}
		case 2:
			cases = []reflect.SelectCase{d, r}
		case 3:
			cases = []reflect.SelectCase{d, s}
		case 4:
			if p.kind == 0 || canWaitRecv {
				return "skip"
			}
			cases = []reflect.SelectCase{r}
		case 5:
			if p.kind == 0 || canWaitSend {
				return "skip"
			}
			cases = []reflect.SelectCase{s}
		case 6:
			cases = []reflect.SelectCase{d, d}
		case 7:
			cases = []reflect.SelectCase{{Dir: 0}}
		case 8:
			r.Send = reflect.ValueOf(1)
			cases = []reflect.SelectCase{d, r}
		default:
			cases = []reflect.SelectCase{{Dir: reflect.SelectDefault, Chan: reflect.ValueOf(1)}}
		}
		i, v, ok := reflect.Select(cases)
		return fmt.Sprintf("%d:%s", i, receiveText(f, v, ok))
	})
	return strings.Join([]string{recv, tryRecv, send, trySend, closeResult, selected}, "|")
}

func bitChannel(x bool) int {
	if x {
		return 1
	}
	return 0
}

func run() error {
	var input strings.Builder
	var rows, wants []string
	add := func(p channelProfile) {
		row := fmt.Sprintf("%d %d %d %d %d %d %d %d %d", p.kind, p.capacity, p.length, bitChannel(p.nil), bitChannel(p.closed),
			p.direction, bitChannel(p.hidden), p.payload, p.shape)
		rows = append(rows, row)
		input.WriteString(row + "\n")
		wants = append(wants, observeChannel(p))
	}
	exhaust := func(p channelProfile) {
		for direction := range 3 {
			for hidden := range 2 {
				for payload := range 4 {
					for shape := range 10 {
						p.direction, p.hidden, p.payload, p.shape = direction, hidden == 1, payload, shape
						add(p)
					}
				}
			}
		}
	}
	exhaust(channelProfile{})
	exhaust(channelProfile{kind: 1})
	for named := range 2 {
		exhaust(channelProfile{kind: 18, named: named == 1, nil: true})
		for capacity := range 5 {
			for length := 0; length <= capacity; length++ {
				for closed := range 2 {
					exhaust(channelProfile{kind: 18, named: named == 1, capacity: capacity, length: length, closed: closed == 1})
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-channel", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive finite reflection channel profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
