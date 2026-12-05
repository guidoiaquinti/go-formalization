# Independent review of `unicode.IsLower`

**Verdict: FAITHFUL**

The pinned Go function recognizes category Ll. The general theorem gives the Latin-1 lowercase intervals plus the micro sign and exact stride membership above Latin-1, with out-of-range values rejected. Independently compared the 162 Lean tuples with the pinned Go category’s R16 after the Latin-1 offset followed by R32, checked strictly ordered nonoverlapping ranges with nonzero strides, and observed Go match expanded table membership across all 1,114,112 code points. Native table-search mechanics are outside scope. [Model](../../../lean/GoLean/Unicode/Classification.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed all 68,671 signed runes per classifier. The domain includes 8,671 fixed boundaries and 20,000 draws per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`, split between Unicode-range and full-width signed inputs. The focused control distinguishes the micro sign from the feminine ordinal and rejects dropping supplementary-plane lowercase letters. [Comparison](../../../difftest/unicode/classification/check.go) · [Reviewer control](../../../difftest/unicode/classification/review/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=IsLower
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/classification/review
```

Evidence SHA-256: `ba5a7e7107c5b57e1e93c2484f3dfaa10ef40951ea2bce7958369442d7b7859d`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
