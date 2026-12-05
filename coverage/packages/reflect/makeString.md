# Independent review of `reflect.makeString`

**Verdict: FAITHFUL**

The pinned helper allocates a string value of the supplied type, stores the given string, clears addressability and applies the supplied flags. The model fixes exact bytes, requested type identity, and raw flags for either normalized read-only input. The modeled flag words match the pinned String kind, indirect storage, cleared addressability and normalized sticky read-only marker. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/reflect/value.go#L3562-L3567) · [Lean model](../../../lean/GoLean/Reflect/MakeString.lean)

On pinned Go 1.27.0 and Lean 4.35.0, Darwin/arm64, the exact selector passed all 3,240 deterministic profiles. The suite includes every singleton byte, fourteen other payloads, four source flag shapes and three requested string types. Four independent controls cover NUL and malformed UTF-8 bytes, empty input, an addressable writable source, and normalization of private and private embedded flags. They distinguish two named string types. Kernel checking rejects retaining addressability or clearing read-only state. Arbitrary flag words, invalid target types, and physical allocation are outside scope. [Comparison](../../../difftest/reflect/make-string/check.go) · [Reviewer control](../../../difftest/reflect/make-string/review/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=makeString
```

Evidence SHA-256: `726ad6561742a9fc03484f76d0a992c3344d9756ec52503c0ef636beed4030d5`
