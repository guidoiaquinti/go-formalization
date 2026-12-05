# Independent review of `reflect.interfaceType.MethodByName`

**Verdict: FAITHFUL**

The pinned method returns zero and false for nil or when no name matches. It compares exact names in table order and delegates the first match to the indexed interface method. The proof's first-match premise constrains only the prefix, so it admits additional matches anywhere in the suffix. Visibility and package path do not enter the lookup comparison. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L1050-L1062) · [Lean model](../../../lean/GoLean/Reflect/InterfaceMethodByName.lean)

The differential check passed all 77 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Six reviewer cases exercised same-spelled methods with distinct package paths and signatures, an exact Unicode hit, prefix and case misses, a trailing NUL miss, and a nil receiver. Both choosing the last match and skipping hidden entries disagree on the collision case. Applying either mutation to the Lean search broke the first-match proof. [Comparison](../../../difftest/reflect/interface-method-by-name/check.go) · [Reviewer control](../../../difftest/reflect/interface-method-by-name/review/main.go)

The model projects exact names and signature descriptors onto identities and delegates construction of the result to the indexed interface method. Method-table construction and invalid non-nil descriptors are outside this review.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=interfaceType.MethodByName
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/interface-method-by-name/review
```

Evidence SHA-256: `8dc4baf754ff71bbafac3716bd75b0cf10cbcc848e104bd97d1e7e8860b003cc`
