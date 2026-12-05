# Independent review of `io.SectionReader.Size`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,547 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by subtracting the live cursor from the section limit.

The repaired result theorem fixes the signed wrapping subtraction of the base from the limit. The other equations establish independence from the cursor and originally requested length. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L558-L559) · [Lean model](../../../lean/GoLean/IO/NewSectionReader.lean)

The differential check passed all 50,547 shared profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Five reviewer cases include ordinary size, signed wrap, and capped size after cursor movement. [Comparison](../../../difftest/io/new-section-reader/check.go) · [Reviewer control](../../../difftest/io/new-section-reader/review/main.go)

The earlier review was **HOLLOW**. Replacing the difference with base minus base made the size zero while preserving the original invariance theorems. That mutation failed profile 0 and also returned 0 for an ordinary length-three section. The repaired result theorem rejects the mutation.

Nil section receivers and concurrent operations are outside scope.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=SectionReader.Size
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/new-section-reader/review
```

Evidence SHA-256: `30b78d19635036152a027600b8269822a15b0f5662c941d0a4038396544689d9`
