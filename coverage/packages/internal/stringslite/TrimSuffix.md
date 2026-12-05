# Independent review of `internal/stringslite.TrimSuffix`

**Verdict: FAITHFUL**

## Pinned-source revalidation

The source removes one matching suffix. The Lean result equals the string projection of CutSuffix, whose theorem establishes the exact byte decomposition. A repeated raw-byte suffix distinguishes removing one occurrence from removing both.

`make diff TARGET=internal/stringslite` passed on Go 1.27.0, darwin/arm64. The shared comparison covered 337 boundary pairs and 60,000 raw-byte samples per declaration using PCG seeds `(17,0)`, `(103,0)`, and `(2027,0)`. The native reviewer control passed ten fixtures and a long-search miss, and each of the ten modeled mutant outputs differed from its expected result.

Evidence SHA-256: `04672d0af7cd98e51c0b9ec86230ff06bc664cd11ad48278bda612b444b2c1c1`

Independent revalidation passed 60,337 raw-byte profiles per declaration and the shared native control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 comparison passed 60,337 raw-byte pairs per declaration. Ten reviewer fixtures and the long-search miss case passed.

Previous evidence digest `ea7391463add7824a6fb2151fd1a67db76c01eb72bf1958c51e72de78f22f8c2`.


## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. The shared comparison agreed on 60,337 raw-byte pairs per declaration. The native reviewer control checked ten distinct mutations and a long search miss.

Previous evidence digest `3bbfbc55b354b45ab7d9f621bac3d8b2856a7c9bcffeb8cb17c376a6ae6174ad`.


The theorem identifies the result with the independently specified suffix cut. The native control includes two adjacent matching bytes and rejects removing both when only one affix was supplied. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/internal/stringslite/strings.go#L108-L113) · [Lean model](../../../../lean/GoLean/Strings/CutSuffix.lean)

The shared comparison covers 337 boundary rows and 60,000 raw-byte samples per declaration from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. It compares the Lean result with a byte-level reference and directly calls the pinned standard library declaration in an overlay. The independent native control checks a targeted case and rejects the corresponding mutant output. [Comparison](../../../../difftest/internal/stringslite/hasprefix/check.go) · [Reviewer control](../../../../difftest/internal/stringslite/hasprefix/review/main.go)

```sh
make diff TARGET=internal/stringslite PACKAGE=internal/stringslite SYMBOL=TrimSuffix
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/internal/stringslite/hasprefix/review
```

I rechecked the pinned Go implementation against the registered model and theorem and replayed the shared comparison with `make diff TARGET=internal/stringslite` on Go 1.27.0, darwin/arm64. All 60,337 raw-byte pairs per declaration agreed. The control passed ten native cases, rejected ten mutant outputs, and passed the long-search miss case.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `ce8d5c96d77f15358af533a65b678cdc8935da704d3dc7d132cabf9fefcd32e9`.
