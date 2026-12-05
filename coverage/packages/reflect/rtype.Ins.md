# Independent review of `reflect.rtype.Ins`

**Verdict: FAITHFUL**

The pinned method checks the kind before returning an iterator. Each
traversal starts a fresh loop over the input descriptors and returns
after the first false callback. The repaired proof covers an arbitrary
list of callback scripts. It equates each traversal's output to a
prefix of the full input sequence through its first false decision.
The eager rejection theorem gives the full non-function panic
diagnostic.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L967-L978) · [Lean model](../../../lean/GoLean/Reflect/TypeIns.lean)

The previous model and replay observed only two traversals. I reapplied
the old two-traversal limit as a truncation of the repaired model's
script list. Lean rejected it at `typeIns_restart` because taking two
traces does not equal the full list of expected prefixes. The repaired
differential reuses one constructed iterator for three-, five- and
seven-traversal scenarios for each function fixture.
[Comparison](../../../difftest/reflect/type-ins/check.go)

The scoped Go 1.27.0 comparison passed 1,618 deterministic profiles,
including named and generic functions, bound and unbound methods,
synthesized fixed and variadic signatures, and six eager non-function
panics. Nil Type, malformed descriptors, callback panics and runtime
metadata layout are outside scope.

The independent reviewer control uses six literal fixtures and calls
each constructed iterator three times. The pinned method had zero
mismatches. Sharing a cursor failed three fixtures, stopping after
two traversals failed three, yielding again after false failed three,
skipping the last input failed two, deferring panic failed two, and
using the kind instead of the type display name failed two.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Ins
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-ins/control
```

[Runnable reviewer control](../../../difftest/reflect/type-ins/control/main.go)

Evidence SHA-256: `569d4b7b4e53fbaba6338cfab4e0ab141186d176f8650134875ce320bdaec619`
