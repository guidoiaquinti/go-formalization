# Independent review of `text/template.isTrue`

**Verdict: FAITHFUL**

The pinned Go classifier treats an invalid reflection value as false with a meaningful result. Array, map, slice, and string truth depends on length. Booleans retain their value, numbers compare against zero, nil-capable categories test nilness, and structs are true. The theorem characterizes both returned booleans for all projected branches, including the default `(false, false)` on an unsupported kind. All current constructible kinds are covered, and fabricated reflect.Value representations are excluded. [Model](../../../../lean/GoLean/Text/Template/TruthValue.lean)

On pinned Go 1.27.0, darwin/arm64, the native test and compiled Lean agreed on all 114,264 profiles, including 264 fixed profiles and 114,000 generated profiles from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The native fixture checks signed zeros, infinities, NaNs, and both complex components. The proof assumes the supplied length, nilness, or scalar observation. [Comparison](../../../../difftest/text/template/truth-value/check.go)

The independent fixture passed eight cases, including a nonnil reflected interface containing false, a nonzero imaginary component, and an empty nonnil slice. A Go overlay mutation changing the struct branch to false returned `(false, true)` for the private empty struct, where the fixture expects `(true, true)`. The control asserts the exact witness. [Reviewer control](controls/TruthValue/main.go)

```sh
make diff TARGET=text/template PACKAGE=text/template SYMBOL=isTrue
GOWORK=off GOTOOLCHAIN=go1.27.0 go run coverage/packages/text/template/controls/TruthValue/main.go
```

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `e487e24ff1846b2cad098ce9ec9de7cf0b0b7ee2af2f06c5bf30ffaabfd218ba`
