# Independent review of `errors.New`

**Verdict: FAITHFUL**

The implementation allocates an `errorString` containing the supplied Go string and returns an interface holding its pointer. Its `Error` accessor returns the stored string. The Lean model represents distinct live allocations with increasing abstract identities and stores the original byte sequence. The two theorems establish exact byte preservation and distinct identities for successive calls. The Go comparison retains both errors, compares their interface identities, and checks their messages byte for byte, including malformed UTF-8. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/errors/errors.go#L62-L75) · [Lean model](../../../lean/GoLean/Errors/New.lean) · [Comparison](../../../difftest/errors/new/check.go)

The scoped comparison passed 51,263 paired calls on Go 1.27.0 darwin/arm64. The domain covers seven boundaries, every one-byte string and 17,000 arbitrary byte strings per PCG pair (17,0), (103,0), and (2027,0). The independent control passed four additional pairs covering empty, format-looking, malformed and combining text. A mutant that reuses identical errors failed all four. A mutant that replaces malformed UTF-8 failed one. The review covers the abstract identity and message contract. Allocator behavior, garbage collection and resource exhaustion are outside scope. [Control](controls/New/main.go)

```sh
make diff TARGET=errors PACKAGE=errors SYMBOL=New
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./coverage/packages/errors/controls/New
```

Independent replay on Go 1.27.0 darwin/arm64 passed both registered programs via `go run ./difftest/errors/new/check.go` and `go run ./coverage/packages/errors/controls/New/main.go`. 51,263 paired calls. The four control pairs rejected error interning in every case and malformed UTF-8 replacement in one case. Sampled cases used PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. [Model](../../../lean/GoLean/Errors/New.lean) · [Comparison](../../../difftest/errors/new/check.go) · [Reviewer control](controls/New/main.go)

Evidence SHA-256: `e273d233b1f9a8ac4650ee0894a7b454854f029ce362332ce7f5ef6370330f92`

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=errors`. The verdict applies to the recorded scope.
