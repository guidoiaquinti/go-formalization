# Independent review of `net/url.URL.String`

**Verdict: FAITHFUL**

Reviewed author commit `e3f3dbc` against Go 1.27.0 `src/net/url/url.go`. Opaque values bypass authority and path rendering. Hierarchical rendering applies authority, relative-colon and omitted-host slash rules before optional query and fragment. The control rejects preserving an unescaped leading double slash when the empty host is omitted.

Pinned Go and Lean matched 603 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Five independent literal cases passed in both implementations. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/net/url/serialize/review` after building `godiff-net-url-serialize`.

Scope covers direct URL values and valid slice geometry. Lean abstracts allocator-selected capacity and zero-capacity backing identity. Native checks nil receiver outcomes.

Evidence SHA-256: `ea5f523133842a1f1cfec2b43732f96868e32bfea661b847861973bf0ca4b23e`

I compared the opaque and hierarchical branches, escaped authority and path, relative first-segment colon, and query and fragment assembly. Lean delegates raw hint selection and component escaping to the existing models.

The current replay passed 603 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 5 fixed reviewer fixtures passed against Go and Lean. Dropping escaped authority details changed one literal output.

Previous fingerprint `183a96eb7d0d07b600b47101f01c34dc89689cc7dbaacf356ca018b7d4eb6a6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d123db2f473216b5a99b85ab9317089f3195e25ed27327cd0e90e9c497655ab3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4b2570da39361d2db4e137bc4c2653aa5cdad4f6b7fd05a7f7b900624b99d6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de933e7bb90821c2874c3e5ce91ce79bb63cdfcbd3a477b66db9342ab5eea0e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06ac4ab1808d1b8b384c825adca85ef84d32ecb9718255ee107c5ad58be9399f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61101c223748b0652a9e0f8ab49714365d6909ab3089b60e7e21b01dcd4ae7fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc4ff83b521bf526a294808fdaa30b1e3a38b83220197fbb6de3f3166521124a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `216f372120abcbe1557f0d3fb6d35d085d8c0691b4afb1138ea63855e9dee79b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72d500678f1411ea5ded94473ee2dc2e96607df8b0c4e5c659cb95b02289d77f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c283481548718f286d314bfc71e77b1788d42df4700137fc9263698b800d6ca8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ef5b5d107c81a13b73c9fdb7fd14aafe595f3317689684bbf5a4a3ec109852b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b427c47aa12f32fab518b81263fd7f18236120ed0bc4e4e1fff615cab15de84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d59e2f5ac8725fd040af526ce62b2e7ade7a36bfe28ecd1b40eaa6b3540c2cc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c7e8e2745b28228eb42d36dddc63cb1ca4e5a02e49abb9b2ab48d26d674d4d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3a585ad99ec0489602c2ebdde91f131b5127a854e07543685fcb28d653128aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c4ac922ae46fb5a26fd8a3e51287a609544ecef3e352230c60ee005b72b613e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f16c98ed55826056b130a05d1d08ec53f6d09090bfcecbb7cd5b9ce8866a27ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cb250470ded7233aaeb78d87a44b901db77006f35d86552f6df1a7b545a064c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4890d3fabdb141cddba04fd99f4d1b0a229835a807043ad1c6ed60898fb2a532`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `388a11a13dc16027ba2ffc180d957877b6301f6b6f1132454f9d77f93369a31e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `220db6f49d7f597f52a7309faa59ce4200f464018e4e681bdcc20877966ac9a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `18892c287c49097ddd33d4399490945af69895225678fb7a71a2ae41828e75f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09ff1c9cb6667ffc3961e35ffb87918d20e57948a5f26c6eae1d51bc55183d20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `546e71b475b5c11a029ef14e0aa1577db133c1ada6eba358922ca01f4b15f159`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `815854f2da08edabef995c95f84beab51ba9d965b8099408e1edf2f9af402eab`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
