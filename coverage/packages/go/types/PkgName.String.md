# Independent review of `go/types.PkgName.String`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 source prints the local name and appends the quoted path when the imported path is nonempty and differs byte-for-byte from that name. Neither the imported package's declared name nor the enclosing package affects the output. The registered equations cover both nil cases and all path branches, and the quoted suffix delegates to the existing Go quoting model. The replay compares bytes on genuine package-name objects, including escaped and malformed UTF-8 paths. Exact panic payload is outside scope. [Model](../../../../lean/GoLean/Go/Types/PkgNameString.lean) · [Comparison](../../../../difftest/go/types/pkg-name-string/check.go)

All 289 pinned Go and interpreted Lean cases and six independent controls passed. Quoting an empty path, comparing with the imported package's declared name, omitting quoting, and treating an absent import as a successful format each failed the registered proof set. With proofs omitted for negative control, those mutations failed reviewer rows 3, 4, 5 and 2, respectively. [Reviewer control](../../../../difftest/go/types/pkg-name-string/review/main.go)

Evidence SHA-256: `1fd518ba2f398755505ad9dcf6bbc8d5d0652dfe6884f9d4fb0d9584dcca330a`
