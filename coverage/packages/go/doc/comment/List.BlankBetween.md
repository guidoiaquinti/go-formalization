# Independent review of `go/doc/comment.List.BlankBetween`

**Verdict: FAITHFUL**

The pinned method first reads `ForceBlankBetween`, which panics for a nil receiver and returns true before inspecting any items when set. With the flag clear, it scans in order. Accessing a nil item panics. The first non-unit content length returns true, including length zero. If all items have length one, the scan returns false. The model's nil-receiver theorem and result theorem cover these cases for every projected list. The result theorem drops the unit prefix and examines the next item, which proves that later items cannot change the result. Panic values and list rendering are outside the claim. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/doc/comment/parse.go#L83-L104) · [Lean model](../../../../../lean/GoLean/Go/Doc/Comment/ListSpacing.lean)

The differential invokes both exact methods and compares their results and Lean's with an expected result computed from the first non-unit item. It passed 65,461 inputs per method on Go 1.27.0, darwin/arm64. The domain includes a nil receiver and all four flag combinations on every list of up to five items over nil, zero, one and two content blocks. Three PCG seed pairs `(17, 0)`, `(103, 0)` and `(2027, 0)` add 20,000 cases each, with up to 32 items and 64 content blocks per item. [Comparison](../../../../../difftest/go/doc/comment/list-spacing/check.go)

The independent control passed seven cases per method and rejected both mutants. For `BlankBetween`, changing the break condition from `!= 1` to `> 1` let the scan reach a nil item after an empty one and panic. Go and the declared property returned true at the empty item. The control also tests the reverse ordering, which panics. [Reviewer control](controls/ListSpacing/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=List.BlankBetween
GOTOOLCHAIN=go1.27.0 GOWORK=off go run coverage/packages/go/doc/comment/controls/ListSpacing/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `6dec7cac2f69dc1cc0fa27b2c02377e182d6ea07aae3a493eb010729b5f6e6d3`

Independent revalidation checked the pinned source and registered theorem, and passed 65,461 profiles and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
