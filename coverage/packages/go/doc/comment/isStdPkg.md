# Independent review of `go/doc/comment.isStdPkg`

**Verdict: FAITHFUL**

Evidence SHA-256: `d74756d71aa4242f0c484396d471878dde476beb6cfb74fdff159b5276cae8da`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 51,677-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Lean proves the source-shaped search returns true exactly for the 41 pinned entries and false for slash paths. The review control tests endpoints, exact case, and raw bytes. Lean rejected the strict boundary mutant. The comparison passed 51,677 profiles including every pinned entry. The comparison used PCG pairs (17,0), (103,0), and (2027,0).

Pinned Go 1.27.0 on Darwin arm64. Uses the exact pinned stdPkgs list and raw Go string byte ordering. Package discovery, parser callbacks and import resolution are outside scope.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/IsStdPkg.lean) · [Comparison](../../../../../difftest/go/doc/comment/is-std-pkg/check.go) · [Reviewer control](../../../../../difftest/go/doc/comment/lookup-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=isStdPkg
```

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
