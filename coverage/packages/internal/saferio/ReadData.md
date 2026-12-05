# Independent review of `internal/saferio.ReadData`

**Verdict: FAITHFUL**

## Current revalidation

The request schedule matches the pinned finite Reader loop. An exact fill succeeds even when the Reader reports an error with it, and an EOF after a completed chunk becomes unexpected EOF. The independent stream fixture checks the 10 MiB chunk and its two-byte remainder. The current comparison passed 60,007 stream profiles. Both target comparisons and both reviewer controls passed on the pinned Go 1.27.0 darwin/arm64 profile.

Evidence SHA-256: `24f7958fb2e3f81cc0052de0f33dadfa18d34f64657d0f5a2fce51c43c071b8a`

## Earlier revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. Both comparisons and both controls passed, covering 120,017 read profiles and 120,144 capacity profiles.

Previous evidence digest `cc8c72403e0d55132075f7be134223f914a021f75cdedcaf63956eac690525f4`.


The current Go 1.27.0 darwin/arm64 replay passed 60,007 stream profiles within the 120,017-profile shared comparison and passed the stream reviewer fixture. The seven boundary profiles accompany 20,000 each from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. The 10 MiB plus two-byte fixture requires a full chunk followed by a two-byte request. Reducing the first request by one byte changes that observable trace. The source and schedule also agree on skipping a zero-length stream call and accepting an exact fill even when the underlying Reader returns an error with it.

Replayed with `GOTOOLCHAIN=go1.27.0 GOWORK=off` using `go run ./difftest/internal/saferio/read-data` and `go run ./difftest/internal/saferio/read-data/review`.

The repaired `readData_schedule` theorem characterizes the complete result and request trace. The specification independently fixes the 10 MiB request, retries the unfinished suffix after each compliant successful short read, converts EOF to unexpected EOF after partial data, and stops on other errors. The previous request-size mutation now fails `streamChunks_schedule`.

The refreshed scoped replay passed 120,017 shared profiles, including 60,007 stream profiles, and the registered two-case reviewer control. The model records request sizes and returned length and status. Native checks compare payload bytes separately. Heap allocation failures and indefinite zero-progress readers remain outside scope. [Comparison](../../../../difftest/internal/saferio/read-data/check.go) · [Reviewer control](../../../../difftest/internal/saferio/read-data/review/main.go)

## Previous HOLLOW verdict

The pinned implementation rejects sizes outside native int, caps its requests at 10 MiB, and uses `io.ReadFull` behavior within each chunk. It distinguishes initial EOF, EOF after partial data, and other reader errors. The model tracks returned length, error status, and request sizes. The registered theorems prove rejection and zero length and check one specific EOF after a full chunk. The successful full-chunk transition and the general request and error behavior remain unproved. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/saferio/io.go#L28) · [Lean model](../../../../lean/GoLean/Internal/Saferio/ReadData.lean)

On Darwin/arm64, the exact selector passed under Go 1.27.0 and Lean 4.35.0. The comparison covers 60,007 stream profiles within 120,017 shared profiles, with seven boundaries and 20,000 each from PCG seeds (17,0), (103,0), and (2027,0). Its Go probe checks returned bytes against known per-response patterns. The model and comparison observe request sizes and do not measure heap allocations. [Comparison](../../../../difftest/internal/saferio/read-data/check.go)

A scratch model using `readChunk - 1` for the first request whenever the remaining size exceeds `readChunk + 1` compiled with all registered theorems. With an ordinary two-response input of 10 MiB followed by two bytes, the pinned Go implementation consumes exactly those two lengths and returns 10 MiB plus two bytes. The mutant requests 10 MiB minus one, then three, then one, and returns unexpected EOF. The shared control passed against the original and rejected the mutation. [Reviewer control](../../../../difftest/internal/saferio/read-data/review/main.go)

Previous evidence digest `759896c199ec869dc6c1ab11c75331fd1624f549b38a65b2bec264b6493ad8b0`.
