# Independent review of `go/types.Checker.isTerminating`

**Verdict: FAITHFUL**

Evidence SHA-256: `130a98dacf8ec4a9f265b379c301f197d1fcb398360bcb0c46be711b43fb7a54`

The model operates on parsed statement shapes and resolved predeclared panic identity. It checks the last nonempty statement in a block, both conditional branches, the default requirement for switch statements, and termination of each switch or select branch. For loops, it distinguishes conditions and direct breaks from breaks belonging to a nested statement, while preserving the target tag on labelled breaks. Those decisions match the pinned Go traversal within the declared statement domain. [Pinned Go implementation](https://github.com/golang/go/blob/go1.27.0/src/go/types/return.go#L17-L183) · [Lean model](../../../lean/GoLean/Go/Types/CheckerTermination.lean)

The differential check directly called the Go checker on 2,292 deterministic profiles. The fixture obtains panic identity from the Go checker and covers both builtin and shadowed calls. The independent control checks 16 independently stated outcomes, including trailing empty statements, an inner unlabelled break, an inner break out of a labelled outer loop, and switch and select boundaries. Rebuilt variants incorrectly treated a nested break to the outer label as terminating, treated a conditioned loop as unconditional, or accepted an ordinary or shadowed call as terminating. The control rejected all three. [Go fixture](../../../difftest/go/types/checker-termination/testdata/checker_termination_test.go) · [Reviewer control](../../../difftest/go/types/checker-termination/review/main.go)

The exact check and restored-runner control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict assumes the stated sufficient recursion budget and the supplied resolved input. Parsing, name resolution, and general expression evaluation are outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.isTerminating
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-termination/review
```
