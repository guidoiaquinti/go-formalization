# Independent review of `unicode.IsMark`

**Verdict: FAITHFUL**

The pinned Go function recognizes category M. The general theorem characterizes stride membership over the entire valid numeric range. The lack of Latin-1 marks follows from the actual table. Independently compared the 313 Lean tuples with the pinned Go category’s R16 followed by R32, checked strictly ordered nonoverlapping ranges with nonzero strides, and observed Go match expanded table membership across all 1,114,112 code points. Native table-search mechanics are outside scope. [Model](../../../lean/GoLean/Unicode/Classification.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed all 68,671 signed runes per classifier. The domain includes 8,671 fixed boundaries and 20,000 draws per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`, split between Unicode-range and full-width signed inputs. The reviewer control checks 1,114,117 signed runes against the union of Mc, Me, and Mn, distinguishing a model that omits an enclosing mark. [Comparison](../../../difftest/unicode/classification/check.go) · [Reviewer control](../../../difftest/unicode/classification/review-categories/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=IsMark
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/classification/review-categories
```

Evidence SHA-256: `c1c2dde3fcc3847a86eb36c24caf97146080cf62daff470501311ba9315907fb`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
