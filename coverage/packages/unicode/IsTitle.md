# Independent review of `unicode.IsTitle`

**Verdict: FAITHFUL**

The pinned Go function recognizes category Lt. The general theorem characterizes every valid stride member above Latin-1 and rejects Latin-1 and out-of-range values. Independently compared the 7 Lean tuples with the pinned Go category’s R16 after the Latin-1 offset followed by R32, checked strictly ordered nonoverlapping ranges with nonzero strides, and observed Go match expanded table membership across all 1,114,112 code points. Native table-search mechanics are outside scope. [Model](../../../lean/GoLean/Unicode/Classification.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed all 68,671 signed runes per classifier. The domain includes 8,671 fixed boundaries and 20,000 draws per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`, split between Unicode-range and full-width signed inputs. The reviewer control checks each of 1,114,117 signed runes against an explicit titlecase set, so omitting the titlecase digraph U+01C5 would fail. [Comparison](../../../difftest/unicode/classification/check.go) · [Reviewer control](../../../difftest/unicode/classification/review-membership/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=IsTitle
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/classification/review-membership
```

Evidence SHA-256: `68a3a4c5ab131dbbc08bc20c1f618328dbe6f195660240b2324362d8748dbcd3`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
