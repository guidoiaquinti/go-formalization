# Independent review of `go/constant.match`

**Verdict: FAITHFUL**

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/Match.lean) · [Comparison](../../../../difftest/go/constant/match/check.go)

Evidence SHA-256: `75ab6753eef8dbae267db317b95c1e01e11ad324ff59f10a4ef3b730b312c23b`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `aa8535745ba5bdcf0737605a411c0def5593bfcc774e1f2854ac714d850ab40e`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `9718ac2bddca0681098ae3cd84539ec5f47692ea90b3adb6a96326d0fe074d3b`.

I checked that this declaration’s model, Go overlay and registered reviewer control match the independently replayed evidence. The new numeric-sign, integer-render and complex-component controls cover separate declarations in this package. The case counts and mutant results recorded here still apply.

Previous fingerprint `2bc6c3e231b6d504bebbad7946048c4dbda122b7e0ead731592d5fc327577ace`.

Go compares carrier rank and swaps the matching call’s inputs and outputs when needed to preserve operand order. Lean captures the carrier and source identity tags. The Go fixture also checks exact dyadic payloads and retained original values.

The current replay passed 405 boundary rows and 120,000 sampled rows across the family check using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. Skipping matching and returning the original pair failed five controls.

Previous fingerprint `f5eacc85bf64e596135357a3eca78a33f2c336b60a533b3070571acf14733ebf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57d28e0a0865bb15b1bdc3106f793bca2985724293aa1af9c5eaea69a9a0eb9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5962631b26def493c0afd68f9364e98ca4d24ddce0d62af497299e03a2a9451d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4314de142c168b8de7762dad4bdf01df77645461c36ec5bd5abd012ac4fefdac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b4a53805197e42021808a75cd95cbe82506270d38505bb849ac1a3ddd06b143`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff201daf24ed26b98d6d61b81ff7e8829ab77ff1d1a5e002ec56db35c1736ba0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6dd831fbe1b81d39c50cd442982f8bf85572cfb7496874b53a1fac74ea0a8e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `535a27ec7cf8bd4d77b9cb2fecc427924b61cec253a8cbcd795c04daf59404f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd95d76b8bbd65b3e0b2c648dfca3ceff41234a01b7ca2660260725597f6c0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f4867a92e5a41c519987922fd7d4315d092e5b538a5e93381ec782557c6ed23`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c01262a106777ffba87198010788b83fe11e895659ee2008c1a07f3a45df68e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd98312005804c881a184364c000ace56fe34912f8a75a9357465880637a01d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16c446e750ffaf7af13297b72d2f2cbceab0eba4d7c996248430209726e85971`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65a6a4ed6c1b9c0ee05b02be22ee6b82d34b0ff25748dd78995eaf66edddcd84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdfa5e81121f8e96ec572cbfbde3126824a8c3460d5ace4e348ba7d9a78db9e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d345daa56ebddd088203620e5408599269c8a17028c3bf46d72127320953065`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6775e9a7c86aa02ba766355f15a0b09e07999837a6216b903643d4611b076934`.

Aligns representations by rank while preserving operand order and original carrier identity where possible. I checked the pinned carrier ranks, equal bool and string rank, the numeric dispatch table and the swap back to input orientation. Native compares identity of retained values and exact rational value after dyadic promotions. Complex lifts preserve the source real operand and add a zero imaginary part.

Pinned Go 1.27.0 and compiled Lean agree on 405 fixed rows and 120,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Eight independent literal fixtures exercise both equal-rank orders, nil and unknown duplication, minimum-int promotion, descending rational-to-float conversion, and identity of equal-valued heap operands. The reviewer checks reject a changed result for each declaration. Every direct match0 call meets its strict ascending-rank precondition. Inexact promotions and arbitrary unsupported carriers are outside the observed payload scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/match/review
```

Previous evidence digest: `cb606e2ca6d5c02dd22e6ff25b59141ce98491fffb02374f36297d1b3a7298af`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
