package io

type pipeReviewError string

func (e *pipeReviewError) Error() string { return string(*e) }

func GoLeanReviewPipeState() string {
	var typedNil *pipeReviewError
	first := pipeReviewError("same message")
	second := first
	values := []error{nil, typedNil, &first, &second}
	for _, initial := range values {
		slot := onceError{err: initial}
		if slot.Load() != initial || slot.Load() != initial || slot.err != initial {
			return "Load changed or misreported the error interface"
		}
		for _, supplied := range values {
			slot := onceError{err: initial}
			slot.Store(supplied)
			expected := initial
			if expected == nil {
				expected = supplied
			}
			if slot.err != expected {
				return "Store left the wrong error interface in the slot"
			}
			p := pipe{rerr: onceError{err: initial}, werr: onceError{err: supplied}}
			expectedRead, expectedWrite := ErrClosedPipe, ErrClosedPipe
			if initial == nil && supplied != nil {
				expectedRead = supplied
			}
			if initial != nil && supplied == nil {
				expectedWrite = initial
			}
			if p.readCloseError() != expectedRead || p.writeCloseError() != expectedWrite {
				return "wrong close error"
			}
		}
	}

	for _, writeSide := range []bool{false, true} {
		for _, oppositeClosed := range []bool{false, true} {
			for _, supplied := range values {
				r, _ := Pipe()
				p := &r.pipe
				closeSide, closeOpposite := p.closeRead, p.closeWrite
				own, opposite := &p.rerr, &p.werr
				fallback := ErrClosedPipe
				if writeSide {
					closeSide, closeOpposite = closeOpposite, closeSide
					own, opposite = opposite, own
					fallback = EOF
				}
				var expectedOpposite error
				if oppositeClosed {
					expectedOpposite = &second
					if closeOpposite(expectedOpposite) != nil {
						return "opposite close returned an error"
					}
				}
				expected := supplied
				if expected == nil {
					expected = fallback
				}
				if closeSide(supplied) != nil || own.err != expected || opposite.err != expectedOpposite {
					return "wrong first transition"
				}
				select {
				case <-p.done:
				default:
					return "close did not close the shutdown channel before its return"
				}
				if closeSide(&first) != nil || own.err != expected || opposite.err != expectedOpposite {
					return "wrong second transition"
				}
			}
		}
	}

	readers := make([]*PipeReader, 3)
	for i := range readers {
		r, w := Pipe()
		if r == nil || w == nil || r != &w.r || r.wrCh == nil || r.rdCh == nil || r.done == nil ||
			cap(r.wrCh) != 0 || cap(r.rdCh) != 0 || cap(r.done) != 0 ||
			r.rerr.err != nil || r.werr.err != nil {
			return "wrong initial state"
		}
		for _, previous := range readers[:i] {
			if r == previous || r.wrCh == previous.wrCh || r.rdCh == previous.rdCh || r.done == previous.done {
				return "Pipe reused an earlier state or channel identity"
			}
		}
		select {
		case <-r.done:
			return "Pipe initialized a closed shutdown channel"
		default:
		}
		readers[i] = r
	}
	if readers[0].closeRead(&first) != nil {
		return "first pipe close returned an error"
	}
	for _, r := range readers[1:] {
		select {
		case <-r.done:
			return "closing one pipe shut down a different pipe"
		default:
		}
	}
	return ""
}
