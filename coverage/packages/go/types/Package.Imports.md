# Independent review of `go/types.Package.Imports`

**Verdict: FAITHFUL**

The pinned method returns the stored slice header directly. The registered equations cover nil receivers and every represented nonnil receiver, including nil and nonnil slices and arbitrary capacity and pointer order. Native checks verify identity and storage aliasing. The independent control uses distinct package pointers with identical names and paths, mutates spare capacity through the returned view, and observes original backing-storage changes through both existing and newly returned views. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/go/types/package.go#L75)

The exact comparison passed 37 deterministic profiles on Go 1.27.0 darwin/arm64. The independent native control and four Lean rows passed. Replacing the returned capacity with the list length failed `packageImports_reads`. With the rejected proof removed, the altered model returned `2,22,11` instead of `3,22,11`.

[Model](../../../../lean/GoLean/Go/Types/PackageImports.lean) · [Comparison](../../../../difftest/go/types/package-imports/check.go) · [Independent control](../../../../difftest/go/types/package-imports/review/main.go)

Evidence SHA-256: `53d9c8bfe3fadce433f15366cdc60727959544eb0a46f2664b4efde0c929856c`
