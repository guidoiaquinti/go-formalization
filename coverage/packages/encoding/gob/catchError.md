# Independent review of `encoding/gob.catchError`

**Verdict: FAITHFUL**

The pinned deferred helper performs one immediate recovery. With no panic it leaves the destination unchanged. A foreign panic value is re-panicked unchanged before any destination access. A concrete `gobError` updates a present destination with the original error interface, even if the interface is nil or typed nil. A nil destination panics only for a recovered concrete wrapper. The four Lean theorems characterize those exhaustive model branches and distinguish a missing destination from a present nil interface token. [Go 1.27.0 source](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/error.go#L32-L42) · [Lean model](../../../../lean/GoLean/Encoding/Gob/CatchError.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 78 deterministic recovery profiles in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=catchError`. The independent native control passed eight cases, including wrapped nil and typed nil, preservation of a noncomparable map payload and its backing storage, foreign wrapper-pointer identity, nil-destination priority, and unchanged observations without a panic. The native control recovers immediately outside a function directly deferring the actual helper. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/catch-error/review`. [Reviewer control](../../../../difftest/encoding/gob/catch-error/review/main.go)

Swallowing foreign panics, preserving the old destination for a recovered wrapper, and suppressing the nil-destination panic each failed kernel checking. The review covers these local recovery branches. Runtime handling of `panic(nil)`, exact runtime panic text and unrelated deferred calls are outside scope.

Evidence SHA-256: `275eb133e2af941f2773c1bb2ce71ac15d82fe1e949bd7b0bcff09396b8ea958`
