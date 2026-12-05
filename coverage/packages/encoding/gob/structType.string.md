# Independent review of `encoding/gob.structType.string`

**Verdict: FAITHFUL**

The pinned source starts each call with a new seen map and returns `<nil>` for a nil receiver. It marks a fresh descriptor before processing the fields in order and prints the descriptor name at a repeated ID. The Lean equations establish the output framing and traversal order for the modeled resolved struct graphs. Nonstruct leaf display is supplied as input.

The exact Go 1.27.0 darwin/arm64 comparison passed 1,324 deterministic profiles. The independent Go and Lean control checks a shared child at two ordered fields, a self-reference, and a nil descriptor. The shared child expands under the first field and contributes only its name under the second. Dropping the child marks fails the shared-child theorem and would expand the child twice. The native control calls the same root twice to confirm that the marks are local to one call.

```sh
make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=structType.string
```

[Model](../../../../lean/GoLean/Encoding/Gob/StructTypeString.lean) · [Comparison](../../../../difftest/encoding/gob/struct-type-string/check.go) · [Independent control](../../../../difftest/encoding/gob/struct-type-string/review/main.go)

Evidence SHA-256: `9867c499a5731013d4ab1aaa4ff19ab25fdd186ca8651a4afc2142c848fe821b`
