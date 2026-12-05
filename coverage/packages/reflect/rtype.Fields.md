# Independent review of `reflect.rtype.Fields`

**Verdict: FAITHFUL**

The pinned implementation checks the struct kind before returning the iterator. Each invocation starts at direct field index zero, yields fields in declaration order, and returns as soon as the callback is false. The Lean prefix theorem counts that last callback and proves both traversals start independently, over arbitrary field identities and callback budgets. The non-struct theorem returns the construction error independently of both budgets. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L944-L955) · [Lean model](../../../lean/GoLean/Reflect/TypeFields.lean)

The differential check passed all 3,531 deterministic profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The independent control checks three uses of one iterator with different stop budgets, direct field names and metadata for a tagged field, embedded pointer and unexported field, and empty and non-struct cases. The Lean control uses distinct field identities in nonnumeric order. A retained-cursor mutant produced `|31|7,11` instead of `|31|31,7,11` on its first control input. The prefix theorem rejected that mutant as well. The original model passed the control after restoration. [Go comparison](../../../difftest/reflect/type-fields/check.go) · [Reviewer control](../../../difftest/reflect/type-fields/review/main.go)

Field construction is abstracted to identities in Lean. Native tests inspect read-only field metadata. The verdict excludes `Type.Field` internals and callbacks that panic.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Fields
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-fields/review
```

Evidence SHA-256: `6341bbf705420c23da7f735da0df00f4b6d7ebe419fbffa7775661c0b307dffc`
