# Independent review of `io.NewSectionReader`

**Verdict: FAITHFUL**

Independent re-review checked the pinned Go 1.27.0 source and the current Lean theorem. The exact comparison and its registered native control passed across 50,547 cases with PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` plus boundaries. Lean rejected a temporary mutation that changed the modeled behavior by using the section base as the limit when addition overflows.

The repaired proof fixes the initialized reader, base, cursor, original length, and effective limit. The limit theorem independently specifies the signed guard and both result branches. A separate theorem establishes saturation of the mathematical sum for nonnegative inputs. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/io/io.go#L486-L499) · [Lean model](../../../lean/GoLean/IO/NewSectionReader.lean)

The differential check passed all 50,547 profiles on Go 1.27.0 and Lean 4.35.0 on darwin/arm64. The shared five-case reviewer control checks an ordinary fitting sum, saturation, zero length, and signed wrap cases while checking the original fields through public methods. [Comparison](../../../difftest/io/new-section-reader/check.go) · [Reviewer control](../../../difftest/io/new-section-reader/review/main.go)

The earlier review was **HOLLOW**. Replacing the fitting sum with zero built every original theorem and failed profile 1. The ordinary input with offset 2 and length 3 also yielded 0 in place of 5. The repaired exact limit theorem rejects that mutation. Removing signed wrapping fails the independently stated arithmetic equivalence.

The model covers initialized fields. Later reads, seeks and allocation identity are outside the construction claim.

```sh
make diff TARGET=io PACKAGE=io SYMBOL=NewSectionReader
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/io/new-section-reader/review
```

Evidence SHA-256: `2f04ab04ca113f46880c5918096c130997cc7bb49ba6c13e3a3af510328be3e6`
