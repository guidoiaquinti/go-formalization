# Independent review of `go/types.Checker.checkFieldUniqueness`

**Verdict: FAITHFUL**

Evidence SHA-256: `371c49942cb63f7118fd23b043beeb30b46959bd31c485849c4c3e45b4774c0d`

The pinned checker seeds a method-name set, skips blank fields, and emits collisions in field order. The model's separate method lookup preserves this behavior because the scoped fields are already unique. Its exported names ignore package identity and its local names include the package path. The diagnostics place the primary error at the method and include an alternate only when the field has a position. [Pinned Go implementation](https://github.com/golang/go/blob/go1.27.0/src/go/types/decl.go#L732-L760) · [Lean model](../../../lean/GoLean/Go/Types/CheckerFieldUniqueness.lean)

The differential check directly invoked the Go method on 1,584 deterministic profiles. It distinguished actual diagnostic code, method or field position, and diagnostic ordering. The control checks eight independently stated outcomes, covering all registered theorem cases and the embedded field. Erasing local package identity in a rebuilt runner produced an incorrect collision for the foreign local field. Reversing the field walk produced `M@100,F@27,M@133,F@20` instead of `M@133,F@20,M@100,F@27`. Both variants failed the control. [Go fixture](../../../difftest/go/types/checker-field-uniqueness/testdata/checker_field_uniqueness_test.go) · [Reviewer control](../../../difftest/go/types/checker-field-uniqueness/review/main.go)

The exact check and restored-runner control passed on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The verdict applies to the direct member sets in the record. Promoted methods, generic types, and declaration collection remain outside scope.

```sh
make diff TARGET=go/types PACKAGE=go/types SYMBOL=Checker.checkFieldUniqueness
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/go/types/checker-field-uniqueness/review
```
