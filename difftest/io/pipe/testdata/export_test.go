package io

func GoLeanPipeSetupMatches(r *PipeReader, w *PipeWriter, previous *PipeReader) bool {
	state := &r.pipe
	if r != &w.r || state.wrCh == nil || state.rdCh == nil || state.done == nil ||
		cap(state.wrCh) != 0 || cap(state.rdCh) != 0 || cap(state.done) != 0 ||
		state.rerr.Load() != nil || state.werr.Load() != nil {
		return false
	}
	select {
	case <-state.done:
		return false
	default:
	}
	return previous == nil || (state.wrCh != previous.wrCh && state.rdCh != previous.rdCh && state.done != previous.done)
}

func GoLeanOnceErrorStore(first, next error) (error, error) {
	var state onceError
	state.Store(first)
	stored := state.Load()
	state.Store(next)
	return stored, state.Load()
}

func GoLeanLoadOnceError(initial error) (error, error) {
	state := onceError{err: initial}
	return state.Load(), state.Load()
}

func GoLeanPipeCloseErrors(readError, writeError error) (error, error) {
	p := pipe{rerr: onceError{err: readError}, werr: onceError{err: writeError}}
	return p.readCloseError(), p.writeCloseError()
}

func GoLeanPrivatePipeClose(reader, writer, failure, second error, writeSide bool) (error, error, bool, error, error) {
	p := pipe{done: make(chan struct{}), rerr: onceError{err: reader}, werr: onceError{err: writer}}
	if reader != nil || writer != nil {
		p.once.Do(func() { close(p.done) })
	}
	closeSide := p.closeRead
	if writeSide {
		closeSide = p.closeWrite
	}
	err := closeSide(failure)
	again := closeSide(second)
	closed := false
	select {
	case <-p.done:
		closed = true
	default:
	}
	return err, again, closed, p.rerr.Load(), p.werr.Load()
}
