# Independent review of `go/types.Named.lookupMethod`

**Verdict: FAITHFUL**

The pinned method unpacks the receiver, checks package access or case folding, searches the origin's methods in declaration order, and returns the same index on the actual receiver. The kernel proofs fix blank rejection, inaccessible unexported names, and the first matching origin index together with the projected receiver method. [Pinned lookup](https://github.com/golang/go/blob/go1.27.0/src/go/types/named.go#L694-L707) · [Origin search](https://github.com/golang/go/blob/go1.27.0/src/go/types/named.go#L566-L583) · [Lean model](../../../../lean/GoLean/Go/Types/NamedLookupMethod.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 720 deterministic profiles across six receiver shapes, twelve names, five requester profiles, and both fold settings. Seven independent controls use a generic instance and distinguish exact from folded lookup, including two Kelvin-sign-equivalent method names and duplicate case-folded names. They check a distinct package object with the same path, foreign misses without expansion, substitution in the selected method, and cache reuse. Kernel checking rejects removing the folding access exception or returning the origin index as the method identity. Generic substitution and unpacking internals are projected in Lean and exercised for the sampled Go instances. [Comparison](../../../../difftest/go/types/named-lookup-method/check.go) · [Reviewer control](../../../../difftest/go/types/named-lookup-method/review/main.go)

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Named.lookupMethod
```

Evidence SHA-256: `82828280476b49926b6a3b0b6599156c4a8b6f24fb16e808411298c16cc40be0`
