# Independent review of `reflect.newName`

**Verdict: FAITHFUL**

The pinned wrapper delegates to the ABI constructor. It stores the exported, tag-present, and embedded bits, then a varint-prefixed name and a tag field only when the tag is nonempty. The Lean equations preserve the raw bytes and check both size guards at (2^{29}), with the name checked first. Reversing the guard order failed the name-rejection theorem. The native fixtures stay within the recorded byte bound. The size guards are verified by the proof and pinned source without allocating inputs near the limit. [Pinned wrapper](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L460-L462) · [ABI constructor](https://github.com/golang/go/blob/go1.27.0/src/internal/abi/type.go#L702-L737) · [Lean model](../../../lean/GoLean/Reflect/NewName.lean)

All 60,168 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64, including 168 explicit profiles and 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. All eight independently specified literal byte controls passed. They cover empty components, raw Unicode and non-UTF-8 bytes, embedded and exported flags, separate allocations, and varint transitions at 127/128 and 16,383/16,384. Removing the embedded bit failed four cases, appending an empty tag length failed five, and limiting lengths to seven bits failed three. The controls only compare bounded bytes and leave the constructed metadata intact. [Comparison](../../../difftest/reflect/new-name/check.go) · [Runnable control](../../../difftest/reflect/new-name/control/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=newName
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/new-name/control
```

Evidence SHA-256: `164c62f5e94141701c9a05b281fea6e4f7bc1044c45a7f42ecdfaaef8af82ad0`
