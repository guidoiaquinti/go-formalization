# Independent review of `time.Duration.Truncate`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationNumeric.lean) · [Comparison](../../../difftest/time/duration-numeric/check.go)

Evidence SHA-256: `97f02cb02bafec17d9541daaa6b39a6056c828f3889b40a501a284b7cc4c417a`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ffbb059afb6883adb2bfa6645f42e74aef395bfed071219a5244ac0718c42ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f03352434c19aa5f3af109cc9b507a1cfc1dd5bef8a6596ec5dec5724609ef91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e591d6d46967c0e7663f7176da3854aabfa1de62bd1247e761212bf087096a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ecd7f2f8b193348591ba14bd9d92949e8769700988f39ad5e894f49972c01d9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59487118c399d61ae1024441d175c513c4fc70899236cfde677cba220efe7d36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a9b82bc30a39b3f81b4055536f5da8a0b26c0961a1be3b08129363052c92b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a80dc40244c267ce4abd2f9e88c8883d02e65343b13a35dd213a145accdd1b54`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9525d23718cbcf8295b51607322dff7cafb5dffd8b182d2c05ccfdde06d70f0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e30ace5f142cdfce745d14c42f1de3bbba551d8f50df9c0bc62fbb77eccacf1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7679c00efbd1359ca7b2de535b07967b55a0bd112974290db72a8c857a593342`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5573debf4f2d7d312e7b0267faf849ef5a43e8ede8f5c1865219f2c19dc5dee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e4f7ccf94746ffae9d65a86436d579fa485295127c9943ae9d0561f6a412119`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d810718dee7c29173ccbc147a94ed41a1453563c0eb6cda83753398a001fbc5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a3f9d0bf5a3b9b6d47235f64d6313842108d3894c488336506bea6d6f53dc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `371a2cb261aeb11c91ab77d781ee5548b76bcc4e4c2776966302d6ed9084db2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f4bc6b7b9ef2abc12c6ef0550936d0c41b1ed6f8aa3f5846577ee307f7b3bad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4ce4191f871b5c251fc9a49d5d4c1d95524b71981845425cf188d92cfe2eb77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d6e9891d134420f57086fbf90742391d373d4709089c88f264aa438d98b4ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c3fd5a5ffc9a9a2340f5f3c562d202d26bdba290fbfc028e14769a91c9f967d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0197f314eb4e40d0d140b0f4eec203ad1a459d49ef0bac2758c51125a8a15ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `468af89c076ad846034fa44b739f40ae4b5beb837c35585535ee68ed46c796fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f88058b56db67ad74712bdc7b5d965a4287dac331868458431a0327b2acddc5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b0a2ade5dcd616bcef30525de4dcc2a86a136cd378eb455691ec9adf8a6fc98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2cb8660432099042f476acc68dfc1a9a8a0fb16f3f7199425f595af79ff5b03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0b321befbb65aa07fe7919c3fd8edfaffc2f3feceadf42bdfb49db995245ad9`.

I checked evidence commit `c98bc74` against pinned Go 1.27.0 `src/time/time.go`. The positive-step source subtracts the signed remainder. The theorem covers the nonpositive guard. The independent negative example distinguishes truncation toward zero from floor rounding.

The direct pinned Go and Lean comparison and independent oracles passed 712 deterministic cases and 20,000 cases per seed using 17, 2718 and 65537 on darwin/arm64 with `go run ./difftest/time/duration-numeric`. Nine independently selected fixtures passed with `go run ./difftest/time/duration-numeric/review`, and twelve wrong observations across the group were rejected. The modeled input scope is signed int64 durations and divisors. [Independent control](../../../difftest/time/duration-numeric/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. A nonpositive step preserves the duration, and subtracting the signed remainder truncates toward zero. The control rejects rounding minus three down to minus four for step two. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 712 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `f0c672fcde934f6d3fb5dae805271d762a75a56a576ab0f31b93b453e008594b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
