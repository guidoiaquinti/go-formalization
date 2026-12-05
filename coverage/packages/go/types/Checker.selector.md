# Independent review of `go/types.Checker.selector`

**Verdict: FAITHFUL**

Evidence SHA-256: `0abe55ff00db1f1cf7173f751fb8c0a3f7337abbf02c0e969fa086f19cf8d1fd`

The repaired model walks named struct member lists by embedding depth. It uses the actual declared member names, object IDs, indexes, pointer relationships, and receiver addressability supplied by the Go fixture. It stops at the first successful level, detects competing paths at that level, and assembles field or method selections or the diagnostic. Qualified constants use a separate imported scope with actual object IDs, types, and values. The compared output includes selection path, indirection, result type, object identity, and modeled method parameters and result. [Pinned selector](https://github.com/golang/go/blob/go1.27.0/src/go/types/call.go#L686-L973) · [Pinned lookup](https://github.com/golang/go/blob/go1.27.0/src/go/types/lookup.go#L147-L282) · [Lean model](../../../lean/GoLean/Go/Types/CheckerAccess.lean)

The Go fixture directly calls the pinned method on 470 selectors. It covers the theorem hypotheses for direct and promoted fields, ambiguous paths, both outcomes for method expressions, and found and missing constants. The independent control checks 14 selector witnesses, including a direct field shadowing an embedded field and a shallower path winning over a deeper path. A rebuilt runner variant that removed embedded-pointer flags reported `field:1:1:0,0:false:true` for `PD.F`. Both Go and the restored Lean runner reported `field:1:1:0,0:true:true`. [Go fixture](../../../difftest/go/types/checker-access/testdata/checker_access_test.go) · [Reviewer control](../../../difftest/go/types/checker-access/review/main.go)

The exact check passed 680 shared profiles and the control passed 28 shared witnesses on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict covers the declared acyclic named structures, monomorphic methods, exported fields, and qualified integer constants. Generic and recursive receivers, interfaces, broader visibility, and `wantType` contexts remain outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.selector
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-access/review
```
