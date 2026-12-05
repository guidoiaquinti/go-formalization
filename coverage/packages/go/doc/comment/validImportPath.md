# Independent review of `go/doc/comment.validImportPath`

**Verdict: FAITHFUL**

Evidence SHA-256: `f93927a5680da6d4d0c7562eb51076999bb1391789f23d8d8a3438d43feb69fe`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 51,280-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64. The sampled profiles used PCG seeds 17, 103 and 2027 on stream 0.

Accepts import paths after the UTF-8 and path guards and validation of every slash-separated element. An initial hyphen is rejected while a later element may begin with a hyphen.

The independent control checked a leading dash and a dash after a slash. The scoped differential comparison and independent Go control passed on Go 1.27.0 darwin/arm64.

Same-package pinned Go overlay and compiled Lean. 51,280 path profiles. The shared profiles include all 256 singleton strings, 24 fixed boundaries and 51,000 sampled profiles from PCG seeds (17,0), (103,0), and (2027,0).

The theorem characterizes validation relative to the existing utf8.ValidString model and the component rule. A slash in valid UTF-8 is one ASCII byte, so the model splits bytes at the same boundaries as the Go rune loop. The comparison exercises the native word width.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/ImportPath.lean) · [Comparison](../../../../../difftest/go/doc/comment/import-path/check.go) · [Native control](../../../../../difftest/go/doc/comment/import-and-text-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=validImportPath
```
