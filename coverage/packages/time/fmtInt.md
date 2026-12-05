# Independent review of `time.fmtInt`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FormatHelpers.lean) · [Comparison](../../../difftest/time/format-helpers/check.go)

Evidence SHA-256: `6efd7b02dcd7e8895a42f2469565695b3648fe8d17a5b8f754d6dd5dc42a92ee`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27b993b41c0b2422466150ba279195181da019190073547987718cd3170cd105`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70529e2d5ff867b99745e0c6359a77ac3876bd47c388846c3713e096559125e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25f7ac9fe26d8d297a85920b59a1e192df3515734ce772b3e56b91b2445d8377`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da67751e8822083bf8fc183644c1ba4e9a7d0454633f5c07016d84db31123654`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4208d5affd705e15b849cc9ed928d8078af7605449392370eaa36f1c6f1ca5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3d683a0bb6ccfde0dbac03b17a909b600285d6b478a3abd1d1b0a630ba7b521`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `013dd6fee4d2160cc72588b346bec17c5e548b37b558372efb363f7ebe82969d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1628a03d37484c150e7d780b3d16eaaecd4ea85944a97ca5851ac2a040a7c5c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a2cf6d89cc2ffcbe2a0f51495e993fef0dcfd6c7b46dd2800b4f9b9b931afcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b77a3fcb9d174dc08fa5fbc5b6ac18a4137b64db19118ec406ec50d2475a1021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ed94ac289c2bfa146b11531f0fa18b2bb6696a7ec577c3fd812a4d24097748b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `540da93534483cca0a2e1fc750148101f68beddc4e2155c7948de6ea4a0b0321`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afc159bbc329b80f62c3a977f8ede88db5d483034e01303dc42fec905203bc8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd5d592738a4d815e41233f7e0a6b182b6a6670d95e52508344739226548a921`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f3cbefd13d85389d2a68cd7a4ff3bead6c3c18671dddb1f092aab2bdd1585d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b585c7c69891c02665badef3f158274dbd1eecae645ff5fb689de707a04319b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9e5612667bfdfcfe5304ba0752a5fdaf7e6b0fce6b6f01e159c5648836555a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c790586bdd1154aa21dc3b2e699d0e79af73c5b169693abbb65b040616045c91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0dbdb45ba3d197d0c51e3ff6303f52024cbce4ef1aa494e49301c162d965e26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f4cc702acab7b9f4e8c8ec012c91cf1950409a2b5841cbc567f8ddd6a188825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ad7480b03ac83fa6567542e3df5eef4847e68325d2628efe94ae9152434333e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d427701f16867fac5614688564fcfec8a3a673d0ee45c00db632ceca05ff6668`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `790af681eccbe23eba2462b001998638090deb879a131af31ee5686a5dcab52b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3205cf5e90f14e7749561a00b8dc38af08d42e8fdf87d0df48f36587ce40a34e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbc0d45d664b8951acf77535b15afbba212e5a20b6d3cedf2f13b990c2492912`.

I checked evidence commit `9ee1961` against Go 1.27.0 `src/time/time.go`. Pinned Go writes from the end of the visible slice toward the front and returns the start index. Zero emits a single digit. The control confirms that a buffer with only two visible cells retains the last two digits of 567 on a bounds panic and preserves the spare backing byte.

Pinned Go and Lean agreed on 2,592 fixed inputs and 20,000 sampled inputs per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/time/format-helpers`. Seven independent cases passed with `go run ./difftest/time/format-helpers/review` and rejected nine incorrect observations. The scoped kernel audit passed. Scope covers uint64 input, legal visible length and backing capacity, and the bounds failure class. Positive precision above 32 is modeled and outside the replayed domain. [Independent control](../../../difftest/time/format-helpers/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model emits decimal digits backward, emitting zero for zero, and preserves completed writes if the visible slice becomes too short. The reviewer control detects ignoring the zero digit and replacing the entire buffer on failure. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,592 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `f40d780d37791af0fca65771d555e5bb879f5263fa8a170b4cccf8637c2b6a98`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
