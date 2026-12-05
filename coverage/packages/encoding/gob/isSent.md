# Independent review of `encoding/gob.isSent`

**Verdict: FAITHFUL**

The pinned predicate reads the field name first. It returns false for nonexported names without reading the type. For exported names, it repeatedly follows pointer elements and rejects channel and function terminal kinds. A nil field pointer panics at the initial name read. A nil field type panics only after passing the name test. The scope is a finite pointer chain and local field metadata. [Pinned helper](https://github.com/golang/go/blob/go1.27.0/src/encoding/gob/type.go#L580-L595)

The current proofs fix exhausted pointer chains via one-step pointer invariance and an independently classified base kind, and separately cover missing types and fields. The name condition uses the first-rune uppercase classifier whose Unicode range membership was independently checked. [Current model](../../../../lean/GoLean/Encoding/Gob/IsSent.lean) · [Name classifier review](isExported.md)

On Darwin arm64, Go 1.27.0 and Lean 4.35.0 passed 53,414 field profiles in `make diff TARGET=encoding/gob PACKAGE=encoding/gob SYMBOL=isSent`. This includes the assigned field-name and terminal-kind product, eight pointer depths, absent receiver and types, and 17,000 random profiles per PCG seed pair `(17,0)`, `(103,0)` and `(2027,0)`. The independent native control passed 11 literal cases. It includes named pointers ending in a channel or function, composite terminal types that contain a rejected kind but remain eligible, and missing types with both exported and nonexported names. Run `GOTOOLCHAIN=go1.27.0 go run ./difftest/encoding/gob/is-sent/review`. [Reviewer control](../../../../difftest/encoding/gob/is-sent/review/main.go)

The earlier proofs allowed the shared base-kind extractor to map function to other because both sides of the valid-input theorem used its return value. The mutant compiled with all earlier theorems and failed exact row `1 0 65|false` for direct function type and field name `A`. With the independent base theorem, the same mutation fails kernel checking, as do stopping at a pointer and accepting an exported field with a missing type.

Evidence SHA-256: `655cba2d65a779c202a56c40663a69ce31d45531940b055704ca6df16f319e56`
