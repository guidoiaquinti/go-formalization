# Independent review of `go/doc.Package.lookupPackage`

**Verdict: FAITHFUL**

Evidence SHA-256: `f0b3da231c5166cd54613cb764e15224341d3dc41c1e968a0e03cd4803e8e0ef`

The import table takes precedence over the package name, including when an empty stored path reports ambiguity. Lean proves the import, fallback, and nil cases. The native control checks precedence, ambiguity and nil panic. Lean rejected accepting the ambiguous entry. The shared comparison passed 51,013 profiles including 13 fixed cases and PCG pairs (17,0), (103,0), and (2027,0).

Pinned Go 1.27.0 on Darwin arm64. Projects Go string keys and paths to raw bytes and maps to association lists with unique keys. Checks lookup outcomes and nil-receiver panic presence. Map construction, lookup timing, panic payload and concurrent operations are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/PackageLookup.lean) · [Comparison](../../../../difftest/go/doc/package-lookup/check.go) · [Reviewer control](../../../../difftest/go/doc/package-lookups-review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=Package.lookupPackage
```

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
