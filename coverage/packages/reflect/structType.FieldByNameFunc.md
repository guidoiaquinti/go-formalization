# Independent review of `reflect.structType.FieldByNameFunc`

**Verdict: FAITHFUL**

The pinned private method scans embedded levels in increasing depth, retains a unique match at the first successful level, and rejects ambiguity at that level. For pure predicates, the Lean theorem connects executable traversal to independently characterized declaration edges and predicate hits. Its terminating frontier distinguishes a unique hit, ambiguity, and exhaustion after any number of match-free frontiers, given sufficient traversal fuel. Stopping at the first match-free frontier failed the induction step. Callback trace, side effects, panic behavior, and equivalence of the source's queue bookkeeping remain outside scope. [Pinned private method](https://github.com/golang/go/blob/go1.27.0/src/reflect/type.go#L1239-L1341) · [Lean model](../../../lean/GoLean/Reflect/StructFieldByNameFunc.lean)

All 280 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64. All nine independent controls passed. They verify full metadata on promoted and hidden fields, a shallow match shadowing deeper matches of another name, different names matching together at the same depth, shared-type embedding ambiguity, and ambiguity between duplicate blank fields. Dropping promoted results and removing index prefixes each failed two witnesses. Selecting an ambiguous field failed four. Returned indexes were read without modifying their backing storage. [Comparison](../../../difftest/reflect/struct-field-by-name-func/check.go) · [Runnable control](../../../difftest/reflect/struct-field-by-name-func/control/main.go)

```sh
make diff TARGET=reflect PACKAGE=reflect SYMBOL=structType.FieldByNameFunc
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/reflect/struct-field-by-name-func/control
```

Evidence SHA-256: `9ae0adcd719420c6378e22e33acbb6409e268ef8aaa5843f3270e95689bd0e05`
