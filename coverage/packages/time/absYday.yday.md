# Independent review of `time.absYday.yday`

**Verdict: FAITHFUL**

The source converts to a one-based ordinal and applies the leap bit only for March through December. Fixed controls distinguish March 1 in 1900, 2000 and 2100 and confirm that February 29 keeps ordinal 60.

The author scope covers the full unsigned day and century words, with regular calendar subfields for the standalone conversions. Native civil-year conversion is parameterized by int width. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 6,954 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent literal controls passed. Omitting day-word wrap or applying the leap correction before January rollover would disagree with the corresponding controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/calendar-conversion/review
```

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/CalendarConversion.lean) · [Comparison](../../../difftest/time/calendar-conversion/check.go)

Evidence SHA-256: `b95621c17f8185dd62c4e2492b040d74aa146cd9f9bf143d45dd2a1d2338e06e`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da8350379c4414e8fce6d1faa07a14b3ce736ac41c6a757ed7193e9ed7706b2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a32f488514cfa9b5ba71f44181d5800c05ec70d75bfde4889de6e9a8e5686858`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1f9460b3ddba4df60fa57d799dd9b5a0638ed62bd8e8cbe2442b1e6cee5aec6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e99470343006f1e9ed202ce0d9273be49f8218f432587406d3d83eba76c9efba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d6d87e8861b5f0c89faa00725d0af61c44f504af8d79a54c521bc8e81aa05ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0978ed3e28de4f9dd8b2dd9556c1ababcee3708704edda1ef5899b82d344f968`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9292f84838cac9507c636c10e20573e66cc556f938e8f76523b13b7d9ed2fad6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ab9ac93894f0df927078070bdfd095dbf5c56155d7561461b7c3e48d9207af5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb575b30f1ebb93561db8adbb6c345512401366e89844200f589917afaf0c604`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d0c0688ce7a14c5a45f9845e92e6b4626d91fe6e13852206c72f91c4a3fcfe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f0d2e6e07775001e2195f0c103493c969716843cd3b2156c1b804eb31a8eee7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b219068c0f995f30de6e0e8d72dce6403ff7504acca96a2a6c5cfb9c2388c36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `480a3d4f53e3c82996ed5765f634249994027c8187cfc2b68c0be5f8e506e43f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb40b553e67bb95a3b691d0e33fa1c70eebaab5a3e36fdc2fcba286dd4963ecd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `437757e279677e003574d46ee235fcb2b36380262762255a6748710d5de87790`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e057ff723e4ff9bb95a0f0e8fe6294f34c2dda8f236159862dd1c2e6ed83dc0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39971d634128886998c7ff5db983196b0a8fb0c26eeac254c2d9b8a50d93986e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d616f1dc02e83a8cbaccd84d0d56db1fba4d23813f1f08f6fe23642e37c3d32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3efb05d417141201c722507163f3a8bc8f9605d274df089ad01968732f5667a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fd7ae82a3e9b5f1bfe5bead73eb194af76e10a41e8119f5f39c541bea68f7e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a94cd09cae89bc3d797fd557d2f975d519d17ec4d391c66f0089f48f71725e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `501b515955fd6f3be60ee852306dc3181a9939db44d888a9af0a44c6c210c23c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b82c8db672fdd3aa7e264bd0e123567a3df2eb360af72fad58eb04a44d1490e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3704b9ce50c55626dfbaa479229a24a59207c9e74393ffaae80009c38d3971d7`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model converts the March year day to a one-based ordinal and applies the leap increment only before rollover. A temporary wrapper omitting the leap increment failed the March 1 fixture. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 6,954 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `2456dc9960aa4f2f1d877c489fc7514b044d1c603c3b05e47b5bbb83113012d3`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
