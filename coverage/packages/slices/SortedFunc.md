# Independent review of `slices.SortedFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/PublicSort.lean) · [Comparison](../../../difftest/slices/public-sort/check.go)

Evidence SHA-256: `e6607914045e145647b807b003fc1cd196b4624907c3d8c7e7aa541152425aab`

## Independent review, 2026-11-28

The source fully collects before starting the comparator, so a producer panic still has zero comparison calls. The new control implements sorting during collection, which compares values before the producer panics. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `056f1885c9a8e216f5b0e4c2f887fa2f028b98107fae1acfc75e6be7a6cc99c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19e942ca9b12b607b3b652d97f0d76d0fd6164cb360b4ce264dff0da748ecf6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e33e4bf0f9a08ca919c2844671b90e8118fa15138abe9ea79cfe08e71fc6ed4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `614699d6de8897425cdce5f1c973f3910aa1e6d18087608a841809882790d37f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a45d91524a28d39ca280539f98f3bea8e8805a939d7b8d00d77a932610230cb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d82f9a4e3f6199568518d9dc349ed6b71b97094af9e306dfe8ce919c61746ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8cd58ed1f94b5b97cc00fc4cf28a5e85ffdbea2010876e15a96538bac6c4c22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `164827fc4dc576cceab028d518b20ebe2a81d56c0f448047c1c47d0a5bc8ef8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef859a731fbd2a7bff5a3eb3de343b9f2ea737ed28706dc953b9cc9a6474fcd3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7f9cb299c7f9380cfdd6da47a08a9712042ad68619ae9ee1a8e28f6839b0ef7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccf63eadce5bc0db0b05e0d7b82d01314535023ad14aa8b8f925ef6b4c6dd2c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `448a28e5736cf1eff0646982643365a5eb969c84547a85c4b05e72db6c1dadad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9afaaf9c2fcb49369748fd832c12712eee7626a97093c8026f8d6b20a3372c0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e781a628eb8a9f5154c6a90e292186151b28da46a006beef24ab850dae668588`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af2b4f5cd6c4d211b984a3bfeb9c0f51fe66ccb80f5ad8f00095f2aa55093bef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b68a48d6baf883e6baef26a18afd28f457c127e3f647377016803a35a35b286`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edf28fcc950f684882550330631a16d81b841bd24f3480f9f478c2f6c69d0734`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaba17851c48ded4523f360cecea4fa350478ed985fe99cd39e6571430a27e16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3457aa10db2cb4ea7299d8df10a9e33e97bdbde0aa2fb85ab2a1f3bcb84fd0aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6498a0dbc4422150f526d776cb8c552dd8df6dc1361ad434a2ffe077236e67df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `606d9e3a174b3c5f34c0d8d93b4dcc5a401366106154e25345f97730e07d05d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `baa645a71c29d89d1c00a60c0a9d551c7ecfaa1cd02e6b5230b622abc8b11e26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72b45004beaad99dfa905c38437d05d5d68e5048726e1d423f0b999b6e184dc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b6fb692d99fae40959f12ba3a93a01011c3583b2870621df552e61a9b0165a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a29296a7d0b34b340b3eed091a5efc710a0ac333893b813270f733ddef36c8a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29b9d81106a7bcdf473278f95abece2ad61aab700edd17bbc5b85bf998a9b63d`.

Exact producer panic identity was preserved after three acknowledged yields, with no comparison. A successful native comparison verified the iterator had already returned. Independent model rows verified comparator panic after collection and no published result. These controls reject sorting while producing and skipping producer failures. Pinned native Go and Lean agreed on 66,563 author cases for this declaration, including 60,000 samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Slices/PublicSort.lean) · [Comparison](../../../difftest/slices/public-sort/check.go)

The reviewer replay adds four hand-computed Lean rows and separate direct pinned Go controls. The scope covers finite int64 and binary64 inputs, scripted comparisons and finite iterators. Arbitrary callback mutation, reentrancy and exact allocation capacity are outside scope. [Reviewer control](../../../difftest/slices/public-sort/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
