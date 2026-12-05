# Independent review of `unicode.To`

**Verdict: FAITHFUL**

The current proof establishes the exact result for every signed rune in the pinned default-table model. The source-shaped binary search returns the same result as a linear scan. Kernel-checked certificates establish the validity and disjoint order of the pinned ranges, and the proof associates a miss with the absence of a covering range. For an alternating span, the modeled low-bit selection equals the independent parity-based adjustment.

The wrapper theorem covers the return value, including the ASCII fast path where present and invalid selectors for `To`. The table is pinned to Go 1.27.0 and Unicode 17.0.0. The comparison exercises 63,308 runes per conversion, including 3,308 deterministic cases and all 2,989 mapped points, with PCG pairs (17,0), (103,0), and (2027,0). An independent Go-only table expansion also agreed on all 1,114,112 code-point slots, signed boundaries, and invalid selectors on Darwin arm64.

## Earlier review history

The lookup-correctness gap described below was closed by the current proof.

The pinned wrapper delegates to the default case table and discards the presence flag. The Lean selector theorems distinguish all three valid mappings and the invalid-selector replacement. Treating title as upper fails the selector and example theorems. The native control checks a titlecase digraph, supplementary mappings, negative and above-Unicode identity, and extreme invalid selectors. [Pinned Go source](https://github.com/golang/go/blob/go1.27.0/src/unicode/letter.go#L262-L265) · [Lean model](../../../lean/GoLean/Unicode/CaseConversion.lean)

The comparison ran 63,308 rune inputs per selector, including 3,308 deterministic inputs. The samples use PCG seed pairs `(17, 0)`, `(103, 0)`, and `(2027, 0)` with 20,000 each. The independent native control checked 14 outcomes for this declaration on Go 1.27.0 on darwin/arm64. The claim covers the default Unicode 17.0.0 simple mappings. [Comparison](../../../difftest/unicode/case-conversion/check.go) · [Reviewer control](../../../difftest/unicode/custom-case/review/main.go)

```sh
make diff TARGET=unicode PACKAGE=unicode SYMBOL=To
GOWORK=off GOTOOLCHAIN=go1.27.0 go run ./difftest/unicode/custom-case/review
```

All six registered Go–Lean comparisons and nine reviewer controls passed on pinned Go 1.27.0, darwin/arm64. The custom-case differential covered 60,280 profiles, including direct calls to To. The invalid-selector and valid dispatch theorems establish selector handling. For each valid selector, the latter gives the result in terms of mapCase, whose private default binary search has no universal lookup-correctness theorem or exact hit/miss result against the pinned ranges. The registered concrete examples do not establish arbitrary mapped and unmapped outcomes.

Review refresh: the pinned evidence was replayed after integrating the path, Unicode membership, tangent branch, and control-node changes. The verdict applies within the recorded scope.

Evidence SHA-256: `bdf00f1817db1e5b7e0bf623eb12ebbe8728d91d1215752ccbe8bb94e49d0b31`

Independent revalidation confirmed the proof gap described above.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation model additions.

Independent revalidation confirmed the model, claim and control after the unrelated XML and documentation evidence additions.

Independent revalidation confirmed the model, claim and control after the new token and lookup evidence was integrated.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder position and documentation additions.

Independent revalidation confirmed unchanged claim-specific evidence after the decoder byte and documentation additions.
