# Independent review of `go/doc.hasExportedName`

**Verdict: FAITHFUL**

Evidence SHA-256: `b80a82debb5715c6a135b464e8b9598c218f597cac0dcfc0d689ad2068891de6`

Scans identifiers in order and returns true at the first exported name, panics at the first nil entry reached, and returns false when neither occurs.

The theorem selects the first decisive result in the scan, including a reached nil pointer. The independent native control checked Unicode uppercase, titlecase, invalid UTF-8, and short-circuit order. A Go source mutation that silently skipped nil pointers was rejected.

Same-package pinned Go overlay and compiled Lean, with a separate Unicode Lu and first-rune reference. 256 singleton byte cases, 16 additional sequence and Unicode boundaries, and 51,000 sampled profiles from PCG seeds (17,0), (103,0), and (2027,0).

Models identifier names as raw bytes and nonnil identifiers by their names. Uses the existing Go UTF-8 first-rune and Unicode uppercase models, independent of identifier validity and object links. Nil and nonnil empty lists both return false. Models panic occurrence without its payload.

[Model](../../../../lean/GoLean/Go/Doc/HasExportedName.lean) · [Comparison](../../../../difftest/go/doc/has-exported-name/check.go) · [Reviewer control](../../../../difftest/go/doc/ast-scan-review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=hasExportedName
```
