# Independent review of `go/doc/comment.importPathOK`

**Verdict: FAITHFUL**

Evidence SHA-256: `681b0f10f794077a6798f3ebf0816289111db12db34067809ba3e8607b1d0d3a`

Independent revalidation checked the pinned source and registered theorems. The scoped comparison passed its 256-profile bundle and the registered reviewer control on Go 1.27.0 darwin/arm64.

Accepts exactly ASCII letters, digits and the bytes hyphen, period, tilde, underscore and plus.

The kernel checked all 256 byte values. Removing the plus byte from the whitelist broke the certificate. The scoped differential comparison and independent Go control passed on Go 1.27.0 darwin/arm64.

Same-package pinned Go overlay and compiled Lean. All 256 byte values plus repeat observations in the shared path profiles. The shared profiles include all 256 singleton strings, 24 fixed boundaries and 51,000 sampled profiles from PCG seeds (17,0), (103,0), and (2027,0).

The model splits the 128-bit bitmap into Go's two 64-bit masks, including byte subtraction for the second count. The kernel checks the whitelist over all 256 byte values.

[Model](../../../../../lean/GoLean/Go/Doc/Comment/ImportPath.lean) · [Comparison](../../../../../difftest/go/doc/comment/import-path/check.go) · [Native control](../../../../../difftest/go/doc/comment/import-and-text-review/main.go)

```sh
make diff TARGET=go/doc/comment PACKAGE=go/doc/comment SYMBOL=importPathOK
```
