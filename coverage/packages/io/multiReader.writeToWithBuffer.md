# Independent review of `io.multiReader.writeToWithBuffer`

**Verdict: FAITHFUL**

The helper adds each delegate count and retains the failed slot and its suffix on error. The Lean theorems constrain the count, error and retained suffix length at a failure following any successful prefix. Dropping the failed slot in Lean fails the head-error theorem. The native control uses a 19-byte supplied scratch and checks backing address through nesting. A partial write of one byte with a sentinel error produced total four, and the retry visited the original failed reader before the outer suffix. The control checks that completed slots are cleared and the remaining slices preserve the actual failed slots at both depths. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/multi.go#L48-L66) · [Lean model](../../../lean/GoLean/IO/MultiReader.lean)

The comparison exhausted 85 deterministic scripts per entry point on Go 1.27.0 on darwin/arm64. The scripts use zero to three nested readers returning zero or one byte and EOF or an error. Failing scripts are replayed to check retry. The native control adds a partial writer failure with a nonzero count. [Comparison](../../../difftest/io/multi-reader-transfer/check.go) · [Reviewer control](../../../difftest/io/multi-reader-transfer/review/main.go)

The models describe nonnegative counts whose total fits an int64. Buffer identity and retention of actual reader objects are checked in Go. Delegated transfer internals and concurrent calls are outside the claim.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=multiReader.writeToWithBuffer
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/multi-reader-transfer/review
```

Evidence SHA-256: `c57711f8ff8d42bfc64b84a71eadb819265749172b122f9ebfbbe3f65934de71`
