# Independent review of `cmd/compile/internal/typebits.set`

**Verdict: FAITHFUL**

Reviewed author commit `a466141` against pinned Go 1.27.0. The core case checks inherited marks, interface data slots, non-heap pointer exclusion, zero-length arrays and the stride of a pointer-bearing aggregate. The scoped Lean theorem passed the axiom audit.

The pinned comparison used 3,360 fixed and 60,000 sampled fixtures at seeds 17, 2718 and 65537. Seven independent bitmap controls reject eight incorrect observations. The comparison uses resolved layouts, an eight-byte pointer compiler setting and bounded valid bit indices. The checked entry is exercised only at valid alignment. Fatal diagnostics and layout construction remain outside the evidence scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/typebits/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/typebits/review`.
Evidence SHA-256: `086562c0de8dd866eb4efa93ac837be38c27f2415689a067c0f46904ed69d594`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a761c6b549e1f14942045aac600002ee6560a766369979382291d8169af3e481`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `c29f416d8995041c24dc1830b30ace10fd867a2f25835747a70ac8de66cb8b0e`.

I independently replayed 3,360 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `6a91e8123868b0dc84eb00035d4b86699408d47e52cf1e17831a0e00c438bfb4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb5724412569e3a661fdc0f10443082841f13115a2f4107fbf7ae74d76f2426d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e1a4aae321e5eb16c4f3af129bb49f20d9ef8fe248c04b7ddc905f429236ba3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b04a3e27b2cf7ebeb391fa2b4945ba25ee21e0bb07923078fe76f87341dea693`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3826631154d09d739f24f3bc92b5805f5c79daa336f8c16902d139bff0492afb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47bddc7aa4d1c6350109cf15448d5f39a889c1215225f9cb53db400f7bff98bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fd25361acfcfe45724c7f2fcbfcecbcf92d5137f55cdd2fee39a1b96df1d151`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4204bcb563878cd366ecb0856622299a7b03858c0258c85b3ca9b57b8779db76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `381c8b10fc9ce31aafc6e52327c5b904af4b96939bc31fa99b150923dd38fa95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f14acebfa376c66795d6c84ecf2d947bad40b0d1b1114b34d97dc72194c70540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94b4b5c5763656584464ddb2ba56978e9fcfdc1e98451b54e043e594030f59e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00943e4efa697bb4d918887b339b28eef35d96887826f753eeedaf2de31c3753`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30321db9c9fcfaedce9b97d3a5e4700320eac445f768ecce8d32c8d377837960`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94f09e2543d96278d243bd017869340941011a3864ddeddb2b1edc797d2ba939`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0a45ad53f6439fc2828d2bbd3d9d791f8cd98c4fa9e5f58af6d51cd44275ecc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebc85337d1c53c47abeeabf68f8345a0340c1675646e90891f3db2cf84fbc4a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1804c3b2d7249258d2f369ffbacf895f1786416b2ad34a5103112076fe08ddc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36c48485ef19a8ff5ff55c25ea3ace7c87552506534ac356c5b468f854d3c402`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec3db7973c7148c55803f80e3b31eb077afb8de28ad30a60d7e538d6f03e8b8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `682dd4b022f7847e80afc7d5b8d9af4f88b813bac17c706072d1ca808f1e262f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aca6d5bc4ee03bf5f29c474663b8c45c926958249f0dc8bb5b1b228343a810b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c2c8d960efff1d51d1fb9a890d0a75d5d27bba18027e84dc22645524e36f4ef`.
