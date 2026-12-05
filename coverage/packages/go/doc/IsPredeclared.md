# Independent review of `go/doc.IsPredeclared`

**Verdict: FAITHFUL**

## Current revalidation

The exact comparison and reviewer controls passed on Go 1.27.0 darwin/arm64. The raw-byte claim and delegated proof scope continue to apply.

Evidence SHA-256: `706c4e6ab028d6e242761198cd7b80467d30e84d12b9b1fab61f81cf281284f1`


## Current revalidation

Pinned Go 1.27.0 darwin/arm64. The recorded raw-byte scope and helper correspondence remain supported. Both comparisons and controls passed on the current tree.

Previous evidence digest `a77b1f65aeae2ea242888b1fb22d7aee8607338ac6a93353876979ee09481f2f`.


The independent review checked the three pinned maps, including the shared reader type table and separate function and constant tables. The theorem fixes raw-byte membership for all inputs. Go and Lean matched go/types.Universe on 58,221 boundary and 60,000 seeded inputs across PCG (17, 0), (103, 0), and (2027, 0). The nine native fixtures distinguish both a type-only lookup and case folding.

The registered comparison and control passed on Go 1.27.0 darwin/arm64. [Model](../../../../lean/GoLean/Go/Doc/IsPredeclared.lean) · [Comparison](../../../../difftest/go/doc/is-predeclared/check.go) · [Reviewer control](../../../../difftest/go/doc/is-predeclared/review/main.go)

Previous evidence digest `2942965d1622719f9c6ea2c1ab88f2140b5a612bcffbeb8972e7ec70c230cb22`.

Independent revalidation confirmed the pinned source, theorem and control scopes. The current scoped driver and reviewer control passed.
