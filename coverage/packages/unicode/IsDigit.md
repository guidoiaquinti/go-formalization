# Independent review of `unicode.IsDigit`

**Verdict: FAITHFUL**

The pinned Go function recognizes category Nd. The general theorem gives the ASCII digit interval in Latin-1 and exact stride membership above it, including rejection of negative and past-maximum runes. Independently compared the 71 Lean tuples with the pinned Go category’s R16 after the Latin-1 offset followed by R32, checked strictly ordered nonoverlapping ranges with nonzero strides, and observed Go match expanded table membership across all 1,114,112 code points. Native table-search mechanics are outside scope. [Model](../../../lean/GoLean/Unicode/Classification.lean)

On pinned Go 1.27.0, darwin/arm64, the shared comparison passed all 68,671 signed runes per classifier. The domain includes 8,671 fixed boundaries and 20,000 draws per PCG seed pair `(17, 0)`, `(103, 0)`, and `(2027, 0)`, split between Unicode-range and full-width signed inputs. The focused control distinguishes superscript two from a decimal digit and rejects dropping Arabic-Indic zero. [Comparison](../../../difftest/unicode/classification/check.go) · [Reviewer control](../../../difftest/unicode/classification/review/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=IsDigit
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/classification/review
```

Evidence SHA-256: `fed55405628ef8fb3de58df162279c2c17c1ef8275503965100b144122a59ba3`

Independent revalidation checked the pinned source, theorem scope and registered control on the current evidence.

Independent revalidation confirmed the existing claim and reviewer control after the default case and fold proof additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
