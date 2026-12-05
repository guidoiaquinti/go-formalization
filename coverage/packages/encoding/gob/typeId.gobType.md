# Independent review of `encoding/gob.typeId.gobType`

**Verdict: FAITHFUL**

The receiver reserves zero before delegating to the current registry lookup. Negative IDs and out-of-range positive IDs return nil. A positive in-range ID returns the exact interface value, including any typed-nil pointer. The three Lean theorems characterize these branches for an arbitrary projected snapshot and preserve the distinction between an absent interface and a token representing a typed-nil pointer. [Receiver](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L207-L212) · [Current registry lookup](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L183-L188) · [Model](../../../../lean/GoLean/Encoding/Gob/TypeIDGobType.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 3,298 deterministic profiles in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=typeId.gobType`. The independent native control passed ten calls. It checks a populated zero slot, distinct live and builtin lookups, two equal-ID distinct pointers, typed nil and nil interfaces, signed endpoints, and an empty registry. The fixture restores saved state inside the type lock. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/type-id-gob-type/review`. [Reviewer control](../../../../difftest/encoding/gob/type-id-gob-type/review/main.go)

Accepting slot zero and reading the next slot each failed kernel checking. A populated zero entry and adjacent nonidentical interfaces distinguish those mutations in the native control. The scope is a local registry snapshot.

Evidence SHA-256: `b93a65ad3f7311b30fd4b037c475fedc0321c20208e93af0d26a89d8b7b0eba5`
