# Independent review of `internal/stringslite.HasPrefix`

**Verdict: FAITHFUL**

## Pinned-source revalidation

The source checks length before comparing the leading byte slice. The Lean theorem equates acceptance with prefix-plus-remainder decomposition. A leading 0xff followed by NUL distinguishes prefix from suffix.

`make diff TARGET=internal/stringslite` passed on Go 1.27.0, darwin/arm64. The shared comparison covered 337 boundary pairs and 60,000 raw-byte samples per declaration using PCG seeds `(17,0)`, `(103,0)`, and `(2027,0)`. The native reviewer control passed ten fixtures and a long-search miss, and each of the ten modeled mutant outputs differed from its expected result.

Evidence SHA-256: `1217904e7da86ae3a481652387f8cbcea896b41526aa94e5aaa357a6c94cd584`

Independent revalidation passed 60,337 raw-byte profiles per declaration and the shared native control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 comparison passed 60,337 raw-byte pairs per declaration. Ten reviewer fixtures and the long-search miss case passed.

Previous evidence digest `b55302d418523422b5bb2c731fb15b681f4afbe74573ce6ed536853504f7b94c`.


## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. The shared comparison agreed on 60,337 raw-byte pairs per declaration. The native reviewer control checked ten distinct mutations and a long search miss.

Previous evidence digest `cd9cd269ec8bcb81d66519331f098e10acbc35ce0b346ce2716c1abc531615ef`.


The proof requires an exact decomposition beginning with the prefix. The pinned length guard protects the prefix slice even when the affix is longer. The native control rejects testing the suffix instead. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/internal/stringslite/strings.go#L16-L18) · [Lean model](../../../../lean/GoLean/Strings/CutPrefix.lean)

The shared comparison covers 337 boundary rows and 60,000 raw-byte samples per declaration from PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)`. It compares the Lean result with a byte-level reference and directly calls the pinned standard library declaration in an overlay. The independent native control checks a targeted case and rejects the corresponding mutant output. [Comparison](../../../../difftest/internal/stringslite/hasprefix/check.go) · [Reviewer control](../../../../difftest/internal/stringslite/hasprefix/review/main.go)

```sh
make diff TARGET=internal/stringslite PACKAGE=internal/stringslite SYMBOL=HasPrefix
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/internal/stringslite/hasprefix/review
```

I rechecked the pinned Go implementation against the registered model and theorem and replayed the shared comparison with `make diff TARGET=internal/stringslite` on Go 1.27.0, darwin/arm64. All 60,337 raw-byte pairs per declaration agreed. The control passed ten native cases, rejected ten mutant outputs, and passed the long-search miss case.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Previous evidence digest `f066fe338b1d540412b4a3da29209031f821ff1c336c886609a46706780335ae`.
