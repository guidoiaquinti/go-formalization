# Independent review of `internal/saferio.ReadDataAt`

**Verdict: FAITHFUL**

## Current revalidation

The schedule preserves ReaderAt errors except EOF on a zero-length call and proves wraparound in the next signed offset. The independent positioned fixture checks both requests in a finite in-memory script. The current comparison passed 60,010 positioned profiles. Both target comparisons and both reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `de233883e641cd959036cb27fd3fb44b68938961726b2a289897c0b92d2d6040`

## Earlier revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. Both comparisons and both controls passed, covering 120,017 read profiles and 120,144 capacity profiles.

Previous evidence digest `29d8849a130279f8d4f2c1d64c47c88b7d7c2b3f03337026054e499e58cdc7dd`.


The current Go 1.27.0 darwin/arm64 replay passed 60,010 positioned profiles within the 120,017-profile shared comparison and passed the positioned reviewer fixture. The ten boundary profiles accompany 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The positioned fixture requires the second signed offset to wrap from a starting value of MaxInt64 minus one after a successful 10 MiB request. The source keeps errors accompanying full positioned reads and makes the zero-length EOF exemption after calling the ReaderAt.

Replayed with `GOTOOLCHAIN=go1.27.0 GOWORK=off` using `go run ./difftest/internal/saferio/read-data` and `go run ./difftest/internal/saferio/read-data/review`.

The repaired `readDataAt_schedule` theorem independently fixes request sizes, preserves the scripted ReaderAt error except for EOF on a zero-length request, and advances offsets with Lean's signed Int64 arithmetic. The previous unbounded-addition mutation now fails `addOffset_int64`.

The refreshed scoped replay passed 120,017 shared profiles, including 60,010 positioned profiles, and the registered two-case reviewer control. The review covers compliant ReaderAt responses, including full reads with an error. Real heap behavior and returned bytes are outside the Lean model. The Go comparison verifies returned bytes independently. [Comparison](../../../../difftest/internal/saferio/read-data/check.go) · [Reviewer control](../../../../difftest/internal/saferio/read-data/review/main.go)

## Previous HOLLOW verdict

The pinned implementation rejects sizes outside native int, delegates bounded chunks, advances the signed offset by each successful chunk length, and preserves reader errors except for EOF on a zero-length request. The registered theorems prove the size rejection and zero-length EOF exception and check a single two-request EOF trace without wraparound. They leave the general signed offset transition and preservation of arbitrary reader errors unproved. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/saferio/io.go#L67) · [Lean model](../../../../lean/GoLean/Internal/Saferio/ReadData.lean)

On Darwin/arm64, the exact selector passed under Go 1.27.0 and Lean 4.35.0. The comparison covers 60,010 positioned profiles within 120,017 shared profiles, with ten boundaries and 20,000 each from PCG seeds (17,0), (103,0), and (2027,0). Its Go probe checks returned bytes against known per-response patterns. [Comparison](../../../../difftest/internal/saferio/read-data/check.go)

Replacing the signed wrap with unbounded addition compiled with every registered theorem. At start offset 9223372036854775806, a scripted ReaderAt completes both ordinary bounded requests of 10 MiB and two bytes. Go passes -9223372036844290050 on the second call. The mutant passes 9223372036865261566. These offsets are passed to an in-memory scripted reader. The shared control passed against the original and rejected the mutation. [Reviewer control](../../../../difftest/internal/saferio/read-data/review/main.go)

Previous evidence digest `00a4ad67057502e5940a071efaaa3d6182423dd80379a4f9554a84d326d55758`.
