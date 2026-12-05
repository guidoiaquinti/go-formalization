# Independent review of `go/types.object.cmp`

**Verdict: FAITHFUL**

The repaired proofs cover both orientations of mixed visibility and independently specify all three outcomes of bytewise package-path comparison. Together with the existing equations they characterize nil and identity precedence, bytewise ordering for unequal names, exported name ties, and missing package metadata for tied unexported names. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/go/types/object.go#L169-L198) · [Lean model](../../../../lean/GoLean/Go/Types/ObjectCmp.lean)

The differential check passed all 21,025 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Six reviewer cases cover mixed visibility in both directions, equal Unicode paths at different package identities, unequal paths with one prefix of the other, and identity precedence for an unexported name with no package. Returning `-1` for both mixed-visibility orientations now breaks the unexported-left theorem. Returning `-1` for equal byte lists now breaks the bytewise package theorem. Both mutations had preserved the registered equations in the earlier version. [Comparison](../../../../difftest/go/types/object-cmp/check.go) · [Reviewer control](../../../../difftest/go/types/object-cmp/review/main.go)

The review covers the projected export classification, genuine variable objects, and ordering or panic outcomes. Exact runtime panic payload and unrelated object metadata are outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=object.cmp
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/object-cmp/review
```

Evidence SHA-256: `b52d7dac8b357424ea44baa9eea1dd04d97fad09b1f579886427edea1952d94a`
