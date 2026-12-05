# Independent review of `time.parseNanoseconds`

**Verdict: FAITHFUL**

Reviewed author commit `734e225` against Go 1.27.0 `src/time/format.go`. Checks delimiter before bounds and caps the input width at ten bytes. The generic instantiations agree on sentinels, negative range marker, short input panic and exact nanosecond value in the stated slice geometry. The control rejects failing to cap the width on one row.

Pinned Go and Lean matched 7,920 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Seven independent literal cases passed and six mutations were rejected. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/fraction-components/review` after building `godiff-time-fraction-components`.

Native format words use machine width. Fraction scale is compared by its raw binary64 bits. Generic fraction parser scope includes raw byte slices with capacity equal to length, with native sentinel identity and no bounds-panic payload comparison.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FractionComponents.lean) · [Comparison](../../../difftest/time/fraction-components/check.go)

Evidence SHA-256: `81463935f1d462e1c49e0d8ce3b366793294c17425e58681d29cf800dd27543d`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14f62f0286ed69476ea164c3a307b2ccbef81b56b9a7374aa6ea5bdf5961b9d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1486f798383376d1f314a5a03f3bb341cfe307cb6ca8a9dce20f3f9d2d2534f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e9d599fae3d6288c47cc720f4cec44d882b73b526fafb2000e5bde566a86940`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db78e5fd979bd0f4f115190d9be6f848620f06c25a659fc1b2fd2b991e1ac525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `423d58121136da790af6c62b2e9b38b87c05fda6f62412d8bb54bf7a38d0657a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64f9899f15391a334c4a623214fc0d6f0d4d1b7ed66fe4cf03f07486f897919d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95b2bb4e83a32a5b2abc9f64a89d5c995d6a8f928552c82de84cacfc08323165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f91329cc8f1c886264f8e845421ef334119592df5086f6c23431d8c6193ee2fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb3027784493396f2af97c2bdb04446a2314da247d8f8632d64a95d848e643db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e7303ddf96a29fa39cfc8abd4b9e80c590d5ff6beb9eaae2174122f98162752`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4c2de9982fb309ff9b0e087cea28cfc1829ad2cbe5001ad1f480f442f017ab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `487e9c30b14ee7f61d0368aa8e2a18de400dc158f0ab8dfe3c878c33e47a686c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30722f07391902c38a01388ca9af1893e53d6aeff71e7120698cde0b54efb607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39430c37deef910cd5137b87b770cedc5b04629492d1f4c38c866fcc444c7134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9e09d0d1974b96e2513191423998292046afd1e5c3521853c483c46051f42cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e90561303b336883cca3fdb56181e8b256663ff1b1bb8d5c8107ea6ea66fc07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1be4e3c0c6f7c708e20c23c84accfb2db578213f4a1189875b1bf2ce5c300390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43dd5f11394dea5d1c12f48caebdbc9795cd69e27574aef7764386b2c2b7bd8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efbeeb33c627b92bd141a061cbd7841f08d4ec219dad819b71ae3d68be0399ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b5514888b1a6884d1fd28d4cb235ca9681ab8c6e31b3ac0d9ae8a316741a46b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a252a6132b494e8f1586ad6e9c66428623d6c5ec190e9e215760b8516ba92287`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d214932c4bcc177f6ec5373658a7c35b3a2d1d3b6fe4a12597c0b1e76e243537`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `409707651a3f1b590a4dc3197a7ae026a58e1c76c9a534a496754d8259269558`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model checks the delimiter before slicing, caps precision at nine digits, preserves negative-range reporting and scales shorter valid results. A wrong bounds panic on the delimiter-error case failed a literal control. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 7,920 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `d9606e094fefc547aef226af9730b416e596b9aa2d9072135fa755d367dd3662`.
