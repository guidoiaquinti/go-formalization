# Independent review of `go/doc/comment.Printer.headingLevel`

**Verdict: FAITHFUL**

I checked Go 1.27.0 `src/go/doc/comment/print.go` lines 58–63 against the [Lean model](../../../../../lean/GoLean/Go/Doc/Comment/HeadingLevel.lean). The method reads the signed `HeadingLevel` field, returns `3` when the field is nonpositive, and otherwise returns the field. The model performs the same comparison on mathematical integers. Since the method performs no arithmetic or conversion, the two theorems establish both branches for every representable Go `int` on a non-nil receiver.

The [comparison](../../../../../difftest/go/doc/comment/heading-level/check.go) checks the exact private method in an in-package fixture and checks the compiled Lean result against the same expected value on each input. I reran all 60,014 inputs on Go 1.27.0, Darwin arm64. They include 14 fixed cases, including both signed extrema, and 20,000 random inputs per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`. All passed.

The [reviewer control](controls/HeadingLevel/main.go) runs the same Go fixture with levels `-1`, `0`, `1`, and `4`. The real method passed all four cases. Changing the comparison to strict less-than failed at `0` with result `0` instead of `3`. Replacing the positive branch's return value with `3` failed at `1` with result `3` instead of `1`. The control checks the exact failure witnesses.

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=Printer.headingLevel
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/go/doc/comment/controls/HeadingLevel/main.go
```

Nil-receiver panic and heading rendering are outside this review's scope.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `958e7088772b723b3ac5c2afdc791ae82f5b66be5a2dde04999f7884853b43b4`

Independent revalidation checked the pinned source and registered theorem, and passed 60,014 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
