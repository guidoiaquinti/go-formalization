# Independent review of `go/types.substList`

**Verdict: FAITHFUL**

The pinned helper calls the callback in input order. The first distinct return causes allocation and a copy of the input; all differing returns are then written to the output, including the first. With callbacks that leave the input storage alone, the observable result is nil precisely when every return equals its input. The model captures this through a trace, positional returns, and a distinct storage identity when any return differs. The inductive callback specification covers arbitrary modeled input lengths, including a panic after earlier replacements. Lean abstracts the panic payload to unit and the allocation timing to an output identity. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/go/types/subst.go#L395-L407) · [Lean model](../../../lean/GoLean/Go/Types/SubstList.lean)

All 80 deterministic Go–Lean profiles passed on Go 1.27.0 darwin/arm64. The Go comparison snapshots the original backing elements, verifies the trace, and writes to changed output to check source independence. The independent Go control adds a nil pointer as a callback return, repeated input identity, distinct pointers with equal metadata, and exact panic identity after a successful earlier replacement. The registered comparison uses nonnil replacement identities. [Comparison](../../../difftest/go/types/subst-list/testdata/subst_list_test.go) · [Runnable control](../../../difftest/go/types/subst-list/control/main.go)

The independent control found zero failures on pinned Go across four fixtures. Always returning a slice failed the unchanged fixture. Ignoring changes after the first failed the two-change fixture. Writing through the input backing storage failed both successful changed fixtures. Swallowing a panic failed the panic fixture. Changing the Lean panic branch to normal return also failed the kernel proof.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=substList
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/subst-list/control
```

Evidence SHA-256: `28d2cd79cda91e590d1862f21b581f0e0415dc9784cdafbeecbc8d77d4c45904`
