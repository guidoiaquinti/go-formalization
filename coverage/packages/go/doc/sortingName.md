# Independent review of `go/doc.sortingName`

**Verdict: FAITHFUL**

Evidence SHA-256: `d19ea10a2e14a53f99e2537d1cfc6b50e3ba493c7d5376bb3089a12e23aaa186`

Returns the raw name of the first identifier of a sole value spec and the empty string for other declarations. A nil declaration, typed-nil sole value spec, missing first identifier, or nil first identifier panics when reached.

The independent native control checked twelve AST inputs. Actual pinned Go mutations selecting the last name and accepting multiple specs both failed.

Same-package pinned Go overlay and compiled Lean. All 256 one-byte names, 40 fixed declaration-shape combinations and 51,000 sampled profiles from PCG seeds (17,0), (103,0), and (2027,0).

Projects declarations to spec cardinality, inspected spec kind, and identifier names. Models nil interfaces, typed-nil values, empty names and malformed UTF-8 bytes. Ignored AST fields and panic payload are outside scope.

[Model](../../../../lean/GoLean/Go/Doc/SortingName.lean) · [Comparison](../../../../difftest/go/doc/sorting-name/check.go) · [Reviewer control](../../../../difftest/go/doc/sorting-name/review/main.go)

```sh
make diff TARGET=go/doc PACKAGE=go/doc SYMBOL=sortingName
```
