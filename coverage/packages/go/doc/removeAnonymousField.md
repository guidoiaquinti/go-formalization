# Independent review of `go/doc.removeAnonymousField`

**Verdict: FAITHFUL**

Evidence SHA-256: `2dd6fbee9fc41c2b808b5bc64ae62d3d7411b95d81c51d819348ece9837501e0`

Removes only anonymous fields whose base name matches exactly, including qualified fields, and compacts other field identities in order into the same backing array. Preserves capacity and nilness. Sets Incomplete when a field is removed and retains its previous value otherwise. On panic, keeps preceding backing writes while leaving the original header and Incomplete unchanged.

The independent native control checked qualified matches, named-field retention, stable aliasing, backing tail and partial writes after a reached nil field. A pinned-Go source mutation keeping imported fields failed the exact compaction assertion.

Same-package Go 1.27.0 darwin/arm64 versus independent stable filtering and backing alias oracle and compiled Lean. Twelve fixed and 60,000 randomized profiles at PCG seeds 17, 2718 and 65537, stream 0. Covers named and unnamed fields, exact raw names, qualified and wrapped types, nil receiver, field list or fields, prior Incomplete, spare capacity, repeated field identities, and retained writes on panic.

Source-shaped projection reusing baseTypeName on finite ASTs. Field identity, nonempty Names, the target expression and baseTypeName dereference failures are the inspected projection. Byte strings use a character-per-byte representation. Typed-nil matched AST nodes share one explicit failure case. Physical addresses and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/RemoveAnonymousField.lean) · [Comparison](../../../../difftest/go/doc/remove-anonymous-field/check.go) · [Reviewer control](../../../../difftest/go/doc/remove-anonymous-field/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=removeAnonymousField
```
