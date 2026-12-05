# Independent review of `go/types.Signature.String`

**Verdict: FAITHFUL**

The pinned method delegates to the default type writer. The writer emits the function prefix, groups successive type parameters by constraint object, writes parameter names in tuple order, and puts the variadic ellipsis before a direct slice's element text or after the append-compatible special type. It omits the receiver from the signature text. Only a single unnamed result is written without result parentheses. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/go/types/signature.go#L155) · [Signature and tuple writer](https://github.com/golang/go/blob/go1.27.0/src/go/types/typestring.go#L437-L506)

The registered `whole_frame` theorem specifies the complete text across arbitrary projected lists and either terminal ellipsis form. Its specification separately captures empty generic groups, grouping order, name omission, variadic placement, and result framing. The model accepts grouped constraints and delegated type spellings. Group discovery, recursive formatting, exotic variadic type sets, typed nil receivers, and hashing remain outside scope. [Model](../../../../lean/GoLean/Go/Types/SignatureString.lean)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 88,754 deterministic cases in `make diff TARGET=go/types PACKAGE=go/types SYMBOL=Signature.String`. The independent public control passed nine literal expectations in both Go and Lean. It covers compiler-produced signatures with nonadjacent repetitions of a constraint and three results, receiver omission, an empty signature, named and unnamed singleton results, ordinary slice and append-compatible variadic tails, and a named byte-slice supplemental case. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/signature-string/review` after building the exact target. [Reviewer control](../../../../difftest/go/types/signature-string/review/main.go)

Five separate Lean mutations failed kernel checking. Inserting a synthetic name on unnamed fields failed the independent field specification used by `whole_frame`. Adding brackets for an empty generic list, reversing constraint-group order, reversing multiple results, and always placing ellipses before the type failed the whole-frame proof.

Evidence SHA-256: `1a95e59df2df9caff5085d58f608e00501100c1677e9fd8d8c11b09558626ef1`
