# Independent review of `go/types.concat`

**Verdict: FAITHFUL**

The pinned source first appends the input into a nil slice, then appends the new element into that destination. The Lean equations establish the ordered output and a different storage identity relative to the input. The differential passed 60,275 cases, including offset slices and spare capacity, using PCG seeds (17, 0), (103, 0), and (2027, 0). Allocation failure, exact output capacity, and storage identity outside this call are outside scope. [Model](../../../../lean/GoLean/Go/Types/Concat.lean) · [Comparison](../../../../difftest/go/types/concat/check.go)

The independent Go control checks a nil input and an offset slice with a sentinel in its spare capacity. Writes through the result and input remain isolated. The direct-append mutant overwrites the sentinel and reuses the input address. [Reviewer control](../../../../difftest/go/types/concat/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=concat
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/concat/review
```

Evidence SHA-256: `a6a7aa1745498e6555188d8fac46be794eb50431e10a1fd590b59bae2ff895f7`
