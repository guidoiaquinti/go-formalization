# Independent review of `internal/stringslite.Clone`

**Verdict: FAITHFUL**

## Pinned-source revalidation

The source returns an empty string directly and copies every nonempty input into a new allocation. Lean proves byte preservation and records freshness as a Boolean projection. The native control independently checks distinct backing pointers for a cloned substring.

`make diff TARGET=internal/stringslite` passed on Go 1.27.0, darwin/arm64. The shared comparison covered 337 boundary pairs and 60,000 raw-byte samples per declaration using PCG seeds `(17,0)`, `(103,0)`, and `(2027,0)`. The native reviewer control passed ten fixtures and a long-search miss, and each of the ten modeled mutant outputs differed from its expected result.

Evidence SHA-256: `7527c7c766c6c7cf45a910efb071a18afd079f2d90136882b444e32ce57eeafc`

Independent revalidation passed 60,337 raw-byte profiles per declaration and the shared native control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 comparison passed 60,337 raw-byte pairs per declaration. Ten reviewer fixtures and the long-search miss case passed.

Previous evidence digest `8f13ac76454e2c7df7dc4f3abac9bae9ae6b3c8cb321265259ed77efee75ac58`.


## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. The shared comparison agreed on 60,337 raw-byte pairs per declaration. The native reviewer control checked ten distinct mutations and a long search miss.

Previous evidence digest `ccd26456f87c79ea1767e43f218373a9bb4aaa3a646ffffc06393b77e9a472be`.


The proof preserves all bytes and marks the nonempty branch as fresh. The pinned source copies nonempty input into a new allocation and returns an empty string on empty input. The reviewer observed distinct backing pointers for a cloned substring, rejecting a mutant that reused the input storage. The theorem models freshness as a flag and the Go check observes pointer inequality on nonempty strings. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/internal/stringslite/strings.go#L115-L122) · [Lean model](../../../../lean/GoLean/Strings/Clone.lean)

The shared comparison covers 337 boundary rows and 60,000 raw-byte samples per declaration from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. It compares the Lean result with a byte-level reference and directly calls the pinned standard library declaration in an overlay. The independent native control checks a targeted case and rejects the corresponding mutant output. [Comparison](../../../../difftest/internal/stringslite/hasprefix/check.go) · [Reviewer control](../../../../difftest/internal/stringslite/hasprefix/review/main.go)

```sh
make diff TARGET=internal/stringslite PACKAGE=internal/stringslite SYMBOL=Clone
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/internal/stringslite/hasprefix/review
```

I rechecked the pinned Go implementation against the registered model and theorem and replayed the shared comparison with `make diff TARGET=internal/stringslite` on Go 1.27.0, darwin/arm64. All 60,337 raw-byte pairs per declaration agreed. The control passed ten native cases, rejected ten mutant outputs, and passed the long-search miss case.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `e6e65a265759ca98444c20cdfa5e9b9d3c50dc7b9caf897302314612dac33c99`.
