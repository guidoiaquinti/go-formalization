# Independent review of `go/doc.Package.lookupSym`

**Verdict: FAITHFUL**

Evidence SHA-256: `fdb62df41bd71adc60a6d4a75ed48f7ee6834f8fcd56f1dce98fbec2e283d89a`

Lean proves verbatim lookup for an empty receiver name and exactly one inserted dot otherwise. Missing and stored-false entries produce false. The native control checks raw and qualified keys and nil panic. Lean rejected omitting the dot. The shared comparison passed 51,013 profiles including 13 fixed cases and PCG pairs (17,0), (103,0), and (2027,0).

Pinned Go 1.27.0 on Darwin arm64. Projects Go string keys and paths to raw bytes and maps to association lists with unique keys. Checks lookup outcomes and nil-receiver panic presence. Map construction, lookup timing, panic payload and concurrent operations are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/PackageLookup.lean) · [Comparison](../../../../difftest/go/doc/package-lookup/check.go) · [Reviewer control](../../../../difftest/go/doc/package-lookups-review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=Package.lookupSym
```

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
