# Independent review of `unicode.IsLetter`

**Verdict: FAITHFUL**

The pinned Go function recognizes category L. The general theorem gives the Latin-1 letter mask as uppercase, lowercase, and the two uncased ordinal indicators. Above Latin-1 it uses the kernel-proved binary-search equivalence to stride membership. The reused proof checks each interval’s bounds and strict adjacency, propagates ordering to arbitrary index pairs, and maintains enough fuel for each searched interval. Independently compared the 647 Lean tuples with the pinned Go category’s R16 followed by R32, checked strictly ordered nonoverlapping ranges with nonzero strides, and observed Go match expanded table membership across all 1,114,112 code points. Native table-search mechanics are outside scope. [Model](../../../lean/GoLean/Unicode/Classification.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed all 68,671 signed runes per classifier. The domain includes 8,671 fixed boundaries and 20,000 draws per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`, split between Unicode-range and full-width signed inputs. The focused control rejects limiting letters to upper- and lowercase, at a titlecase letter and an uncased letter. [Comparison](../../../difftest/unicode/classification/check.go) · [Reviewer control](../../../difftest/unicode/classification/review/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=IsLetter
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/classification/review
```

Evidence SHA-256: `c6623836dfce9323afc87c6d8f2e98966b71a0c1ee34dbbf739c30acbfffa7da`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
