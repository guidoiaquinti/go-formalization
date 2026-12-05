# Independent review of `runtime.moduledata.textAddr`

**Verdict: FAITHFUL**

The pinned native path starts with the contiguous base plus offset. It only scans a multiple-section table, uses the first matching interval, and accepts an ending offset only on the final section. The model's first-match, final-section, and gap theorems characterize these outcomes for arbitrary bounded section lists. Making every interval right-inclusive failed the kernel proofs for skipping and selecting sections. The registered scope assumes nonwrapping arithmetic and a result at or below `etext` in the multiple-section path. It excludes Wasm and the runtime fatal path. [Pinned method](https://github.com/golang/go/blob/go1.27.0/src/runtime/symtab.go#L695-L716) · [Lean model](../../../lean/GoLean/Runtime/ModuleTextAddr.lean)

All 60,013 exact Go–Lean profiles passed on Go 1.27.0 darwin/arm64, including 13 boundaries and 20,000 profiles from each PCG seed pair `(17,0)`, `(103,0)`, and `(2027,0)`. All 13 independent literal address controls also passed. They use a detached, ordered four-section table with adjacent and separated sections, a nonzero first start, and a final endpoint whose address equals `etext`. The control also checks zero and one section. Making all intervals right-inclusive failed three cases, dropping the final endpoint failed one, removing the gap fallback and stopping after two sections each failed four, and relocating one section failed one. The numeric addresses are never dereferenced. [Comparison](../../../difftest/runtime/module-text-addr/check.go) · [Runnable control](../../../difftest/runtime/module-text-addr/control/main.go)

```sh
make diff TARGET=runtime PACKAGE=runtime SYMBOL=moduledata.textAddr
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/runtime/module-text-addr/control
```

Evidence SHA-256: `58a40630b572a4ed429328bbc676ff9d11475b0265198b7efa487fe661fce90b`
