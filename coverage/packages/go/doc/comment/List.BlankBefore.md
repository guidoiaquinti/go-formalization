# Independent review of `go/doc/comment.List.BlankBefore`

**Verdict: FAITHFUL**

The pinned method reads `ForceBlankBefore` and uses short-circuit OR. Reading the flag panics for a nil receiver. A true flag returns true without inspecting the items. Otherwise the method calls `BlankBetween`, so its force flag also returns true and the first nil or non-unit item decides the unforced result. The model's nil-receiver theorem and result theorem establish those cases for all projected lists. The projection preserves item order and content length. It covers whether a call panics and excludes the panic value and list rendering. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/doc/comment/parse.go#L72-L104) · [Lean model](../../../../../lean/GoLean/Go/Doc/Comment/ListSpacing.lean)

The differential invokes both exact methods and compares their results and Lean's with an expected result computed from the first non-unit item. It passed 65,461 inputs per method on Go 1.27.0, darwin/arm64. The domain includes a nil receiver and all four flag combinations on every list of up to five items over nil, zero, one and two content blocks. Three PCG seed pairs `(17, 0)`, `(103, 0)` and `(2027, 0)` add 20,000 cases each, with up to 32 items and 64 content blocks per item. [Comparison](../../../../../difftest/go/doc/comment/list-spacing/check.go)

The independent control passed seven cases per method and rejected both mutants. For `BlankBefore`, putting the `BlankBetween` call first made a list with `ForceBlankBefore` set and a single nil item panic. Go and the declared property returned true. [Reviewer control](controls/ListSpacing/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=List.BlankBefore
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/go/doc/comment/controls/ListSpacing/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `f91fc6cb42008860c7462190ae198640e9da51176bbaee8918e94e3379fcc227`

Independent revalidation checked the pinned source and registered theorem, and passed 65,461 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
