# Independent review of `reflect.rtype.Field`

**Verdict: FAITHFUL**

The pinned method checks the struct kind before validating the index.
For a valid index it projects the direct field's type descriptor,
name, tag, offset, embedded flag and owning package when unexported.
The result has a singleton index path even for an embedded field.
The valid-field theorem specifies every field in that result. The
remaining theorems characterize negative and past-end indexes, and
the precedence of the non-struct diagnostic for any index.
[Pinned implementation](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L772-L778) · [Metadata and index projection](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L1167-L1202) · [Lean model](../../../lean/GoLean/Reflect/TypeField.lean)

The scoped Go 1.27.0 darwin/arm64 comparison passed 205 deterministic
profiles. Compiler and independently computed offsets enter the
model as field metadata. Actual type identity is checked by the
descriptor-to-ID table. The index slice is compared by contents
across the static-index boundary. Slice storage and runtime layout
remain outside scope. [Comparison](../../../difftest/reflect/type-field/check.go)

The independent reviewer control uses ten literal field and panic
expectations. It checks exact descriptor identity, compiler offsets,
nonempty tags, package ownership, direct index paths, and precedence.
The pinned method had zero mismatches. Using the index as the offset
failed three fixtures. Erasing named type identity failed two.
Omitting the package or tag failed one and two, respectively.
Expanding the embedded index path or truncating the index each
failed one. Checking the negative index before the kind failed two.

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=rtype.Field
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/type-field/control
```

[Runnable reviewer control](../../../difftest/reflect/type-field/control/main.go)

Evidence SHA-256: `3e3c34a7009367b428bf603b959c51b4d6b8418082ccda91e1e931236144f604`
