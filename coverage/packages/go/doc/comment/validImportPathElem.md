# Independent review of `go/doc/comment.validImportPathElem`

**Verdict: FAITHFUL**

Evidence SHA-256: `5988c8801d9f5a03010b13935e6d0a09eb397a3ee2971024ca7e081221e27c20`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 51,280-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Accepts a nonempty element with no leading or trailing period and only the allowed ASCII import-path bytes.

The independent control checked interior and edge dots. The scoped differential comparison and independent Go control passed on Go 1.27.0 darwin/arm64.

Same-package pinned Go overlay and compiled Lean. 51,280 element profiles. The shared profiles include all 256 singleton strings, 24 fixed boundaries and 51,000 sampled profiles from PCG seeds (17,0), (103,0), and (2027,0).

The kernel proves the exact element rule using the byte whitelist. The differential samples elements without restricting them to valid UTF-8.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/ImportPath.lean) · [Comparison](../../../../../difftest/go/doc/comment/import-path/check.go) · [Native control](../../../../../difftest/go/doc/comment/import-and-text-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=validImportPathElem
```
