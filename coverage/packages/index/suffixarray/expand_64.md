# Independent review of `index/suffixarray.expand_64`

**Verdict: FAITHFUL**

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/ExpandLms.lean) · [Comparison](../../../../difftest/index/suffixarray/expand-lms/check.go)

Evidence SHA-256: `d19e323f3bf743395e201c5cd7d5440416d641fa514c03ecc12b044884ebd3ed`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26c9de5f2bdef541a8c1baf58b402d495bb3507ee37f5bba4d516e39e4d4fc2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaee21f3cd66d85e26eb84e9e4b6b0681cfc89ddcb04f509c52a007f931df428`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a33a54634da1d7cc00e15b22028c5e8e002cb7d98e150698524d56e579f7216`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0f08dc2ce3a195d15a1902d8ab9f9412d6b8aa80f486d7793f23f7be052b7a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a643c4b7ac387383c30393491d2077d3bf6e851a0bff4f314ad360ea4c7afd45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `305f70bf38ef222ef651edc92dae81c92bcf7c12698e999a592f2a69c63312a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ae273443d511cac5c68faaff3ac0a52d012f14568a715cb4188309d69e09c93`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28d7dc8f7db1b7aaeffa80c1275235cb15542985860ba392e397e0e36c00df72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39968e93d25b25aa69868d210caf99685ff2d5ad01782ccfba17fb3c294b2e5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `520e3e40826fa12c450e795b5d76b61c2ede720aa280931950468c1b622ad4ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b9b7854d0d9d60a4fc88fe193c2d1c9346ad63a4c975eee6d8bbd936f8ab24c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ddb16be536ac1b2a834842b3a4d94d4db441b360117a2cd01b5e568918df670`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9d6708d6919f3fcf14fa9cef9d0cdcb2f663559a37f1dfec003e20ff8587e22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `935b937983607486f878f64cdbe4b0a431eb1c0d7ea784858997ff6e896d9f5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3cafdb82eec2fca46973e368781a75136d035c02e0da111911434023a34b50a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0d9bcf414eb54d86b5ea161c2490776930f5da8eb415fea1c26b18a56a66bf2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45d3a665531a1d6de7bf2f89dae36af4dd2fa23688dbf492b2fba66a0c14fa5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `737d3691291cbadac2283627551417350d6bac3bffb1ba5f62a76b76cd38423d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c128b7111f60fe47007e5b19a12a68f19c4c0a32a11b1438b9479e0686819b4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fd264a0728e77e4981fe369dfa129751c16c56e1b14ebf57d21ac31bd38de18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `166dc0f37ce175d981f9576559899ce7fcfa09393ac12f37dc3a10718924ceb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c01e731a93cd8dbac40260d4e503e5ed617ee80165743505cd3e87fb1f4a68cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8519fc8dfb6ff541cfd9751cba34726eec5a944e1de7fa6e308cb4280d2d34f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1df892e27d85b9a1efa1988a4579ae9b1bc6640d1fea3c76541b717245b47a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c976446e99d95440bd459d53404d5fdce0147ee5b49a88f4a01f550bbfc400f0`.

I checked evidence commit `95f1348` against the Go 1.27.0 SA-IS expansion loops. The source uses the supplied alphabet geometry and signed 64-bit symbol and suffix cells. Native fixtures represent wide symbols by doubling bytes, including the profile with symbol 510. The backward sweep takes each compacted LMS entry and reserves the highest remaining slot in its symbol bucket. It preserves the relative order of entries within a bucket and clears the other suffix cells.

Pinned native Go and Lean agreed on 8,178 exhaustive ternary-profile rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/index/suffixarray/expand-lms`. Four independent rows passed with `go run ./difftest/index/suffixarray/expand-lms/review` and rejected seven wrong field expectations across the variants. The controls cover equal-symbol placement, zeroed holes, nil or cold or warm frequency state, and preservation of spare backing. The scoped kernel audit passed. Scope assumes a nonempty lawful sorted LMS prefix, disjoint buffers and representable indexes. The ranker in the oracle is fixture generation. Sorting a whole suffix array and malformed intermediate states are outside scope. [Independent control](../../../../difftest/index/suffixarray/expand-lms/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. For nonnegative int64 symbols, the model reserves each slot by decrementing its upper bucket boundary and walks backward to preserve the compacted order. It clears other slots and retains spare bucket and frequency cells. Four fixed rows checked all profiles, rejecting seven incorrect field values across the group. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 8,178 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `fcf38722421cfe7c2158b6360b0eccb23219c7363cb598c82bf15083b2ef76a0`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
