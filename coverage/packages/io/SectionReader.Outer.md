# Independent review of `io.SectionReader.Outer`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,547 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by returning the live cursor as the original base.

The registered theorem reconstructs the original reader, base, and requested length by value even after an arbitrary cursor change. The theorem does not depend on the constructed limit. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L561-L567) · [Lean model](../../../lean/GoLean/IO/NewSectionReader.lean)

The exact shared comparison passed all 50,547 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. Five shared reviewer cases compare native and Lean observations, including a typed-nil reader, a section capped at MaxInt64, and signed boundary cases. Go checks the original outputs both before and after a cursor move. Returning the cursor or the capped length in place of original metadata contradicted the fixtures and broke the registered theorem. [Comparison](../../../difftest/io/new-section-reader/check.go) · [Reviewer control](../../../difftest/io/new-section-reader/review/main.go)

Nil section receivers and concurrent operations are outside scope.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=SectionReader.Outer
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/new-section-reader/review
```

Evidence SHA-256: `6766b6880cd1de8a70b366a9faa8ef496e49e4168a8b9dc386db81355cd86da0`
