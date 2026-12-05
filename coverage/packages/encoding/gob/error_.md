# Independent review of `encoding/gob.error_`

**Verdict: FAITHFUL**

The pinned helper constructs a concrete `gobError` with the supplied error interface as its only field and panics with that value. It never needs to inspect, compare, or format the payload. The Lean theorem quantifies over each payload token and fixes both the panic occurrence and the concrete wrapper containing exactly that payload. The scope ends at immediate recovery. Error formatting, unwinding outside the call and subsequent handling are outside the claim. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/error.go#L20-L30) · [Lean model](../../../../lean/GoLean/Encoding/Gob/ErrorWrapper.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed all eleven deterministic cases in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=error_`. The independent native control passed seven additional cases. It checks nil interfaces, typed-nil pointers, maps and functions, a non-nil pointer, shared map storage, and a closure's live capture. The custom error methods panic if invoked, so the control also detects accidental formatting. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/error/review`. [Reviewer control](../../../../difftest/encoding/gob/error/review/main.go)

Replacing the panic with a normal return and panicking with the raw payload instead of the wrapper each failed `gobErrorPanic_exact`. The control's concrete type assertion distinguishes either mutation immediately, including when the supplied interface is nil.

Evidence SHA-256: `4252dbfc39c1d4cd91288b2324b20f848b0afb71b48bb4a5cb515ed67975a0ac`
