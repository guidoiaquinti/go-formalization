# Independent review of `go/types.Checker.recordBuiltinType`

**Verdict: FAITHFUL**

Evidence SHA-256: `d29d6c98107cd29be616995b0b0a742bff7b7e3fcf2963ca32486bcb89b9116d`

The pinned checker writes the supplied signature in builtin mode with no constant value at every parenthesis in the chain and the terminal identifier or selector. It does not descend into selector children. The Lean equations establish each traversal branch and preserve a disabled output map. The native comparison checks exact TypeAndValue fields against the entered signature. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/recording.go#L59-L93) · [Lean model](../../../lean/GoLean/Go/Types/CheckerRecordBuiltin.lean) · [Comparison](../../../difftest/go/types/checker-record-builtin/check.go)

The exact check passed 336 deterministic profiles on Go 1.27.0 Darwin arm64. The independent Go control records a parenthesized selector with a supplied signature. It checks all three visited nodes, preservation of the qualifier, selector child and distinct same-spelling node, and the nil-map case. A terminal-only write would miss both parentheses, and traversing selector children would overwrite their markers. Signature synthesis and malformed ASTs are outside the claim. [Control](../../../difftest/go/types/checker-record-builtin/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.recordBuiltinType
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/checker-record-builtin/review
```
