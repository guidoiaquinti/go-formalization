# Independent review of `internal/stringslite.Index`

**Verdict: FAITHFUL**

## Pinned-source revalidation

The Lean theorem requires an exact byte match and excludes all earlier offsets or every candidate on miss. A repeated long needle after many failed candidates checks the least offset and a separate long case checks absence. The source cutover and fast-path choices are outside the claim.

`make diff TARGET=internal/stringslite` passed on Go 1.27.0, darwin/arm64. The shared comparison covered 337 boundary pairs and 60,000 raw-byte samples per declaration using PCG seeds `(17,0)`, `(103,0)`, and `(2027,0)`. The native reviewer control passed ten fixtures and a long-search miss, and each of the ten modeled mutant outputs differed from its expected result.

Evidence SHA-256: `dff03a53aed439dc2a76ba6da9c842b10e64dab8e569fae8235fa91829611c4f`

Independent revalidation passed 60,337 raw-byte profiles per declaration and the shared native control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 comparison passed 60,337 raw-byte pairs per declaration. Ten reviewer fixtures and the long-search miss case passed.

Previous evidence digest `754eaed09ddaf637b81c94bc4af6b7796824a7503a7abab2c5afb8d6e84bdd6b`.


## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. The shared comparison agreed on 60,337 raw-byte pairs per declaration. The native reviewer control checked ten distinct mutations and a long search miss.

Previous evidence digest `520c2dea0f81c9c73ca3ab9bb5f6bbe054b802d8703f797e549910dc96e81f5a`.


The proof requires an exact match and excludes every earlier candidate, with a separate no-match outcome. The native control rejects returning the second occurrence after a long run of failed candidates, and checks a long-search miss. The model abstracts the choice of search algorithm. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/internal/stringslite/strings.go#L28-L78) · [Lean model](../../../../lean/GoLean/Strings/Substring.lean)

The shared comparison covers 337 boundary rows and 60,000 raw-byte samples per declaration from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. It compares the Lean result with a byte-level reference and directly calls the pinned standard library declaration in an overlay. The independent native control checks a targeted case and rejects the corresponding mutant output. [Comparison](../../../../difftest/internal/stringslite/hasprefix/check.go) · [Reviewer control](../../../../difftest/internal/stringslite/hasprefix/review/main.go)

```sh
make diff TARGET=internal/stringslite PACKAGE=internal/stringslite SYMBOL=Index
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/internal/stringslite/hasprefix/review
```

I rechecked the pinned Go implementation against the registered model and theorem and replayed the shared comparison with `make diff TARGET=internal/stringslite` on Go 1.27.0, darwin/arm64. All 60,337 raw-byte pairs per declaration agreed. The control passed ten native cases, rejected ten mutant outputs, and passed the long-search miss case.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `675b6dfea216921f8d6fb015dcac4fe31a461899ceefd7a2a2154f855be48753`.
