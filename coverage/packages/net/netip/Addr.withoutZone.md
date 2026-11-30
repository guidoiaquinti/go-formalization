# Independent review of `net/netip.Addr.withoutZone`

**Verdict: FAITHFUL**

Evidence SHA-256: `28c759a22726f9ff6a9afc06a49d37287ea55a85ef0803e9390933a6d5392895`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d460cc2b61bae477cfefc4ae0eb2a92c125fbc07aeeab35402213a0977f245a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `57c70b1408499dc83667b9a774c813ab7677a24d7fbbe00404999243abd611eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27c5e25964be50de84df65599e82421d69ea043324feda79251ad2877cf393aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bebb850cb31436d1d5620549f2a1bf051c5341b33dad816e5e08365fa925855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32ecb70232a490795fc2b13e7d5635e31274160a504abbc4e82e7589c21a9d7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94d85b1f5b0f1a86e45d32076f036a89f7de0be026389ee14b6efa4fed00adb2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `270b4ea5da973ab7ba864a55f23358aecef42e8838c2dee1b93e115897320af3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73c50565d3085afa400f466f80ee70e02164b1d94cd368bb978330226bb9975a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `488bfcdfb64d3d87dce05b9d81a1ab3e287d5b2385637fd1e4b369528099d46f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79918c7ec36590e0d7729de751a6a428f9158645a4ff13d8ab83c0409f5756cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a920277e3022a2ddb89bd663fa4da55fd132857c262a17ff32f1e3513ce5086`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33c9c60e9d67b4295a52edb6e7c5a959d3fe94af293d64513d4dc22713c04a43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51f8a3398e21bb0001d1e2d97706558e4fd10125845ae1c6879655436580240d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da5a43ffb6310bdfc0851cf7955bf1aa67af159eb255d5a324a0ea3030599e18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `618ac4781746ecefdd3847510b0bad59be1ba0eee67314430eb02331f6b7dbd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10141ce05e32598d6e325c49b9782dc6189dee52e13401d1401d724359b66ed1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5d962476510c8d5c4547514278aba5a573373c578cd65bd105b802259ab59cee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35a24cabfeb38eaec3e2e34990b3b0bc45fa66eee67021178bc2f15ccd1ea615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12f08f33f0d0446cd9b20820a0f1c16d3ccbfd40eed4a5d0df0041d4c8ce1814`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `420af8ff9fac25339eb88436acd379e757e3447cffedd2e4fce81bca580485cd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2a2aa31ed8729a2ae73ba466d45d8ea0d3e9a9349721fb9cb4e932e6eeb09a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `092c228428e39b7d634d2cb808e9334fc03a217c5ae4d76827e51749dee654d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53d3c98aa0f0c1f0d5fbe829604818487611d11b44000c70273b496dc123f292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4371c122080d0121dbb9ff19e75d6b6c93d7c7b05214a43e1af38b0502779307`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52fb9ac2b4e9016f6d72df5a6ade649098cf0fb3fce8989585881146d4fef9ff`.

I compared the Lean model and native overlay with the pinned Go 1.27.0 declaration. The helper leaves family and both limbs intact and clears the zone only for IPv6, returning an equivalent unzoned IPv6 address.

I ran `go run ./difftest/net/netip/addr-fields/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. The checks distinguish premature index rejection, unmapping a sixteen-byte address, retaining an IPv6 zone, and treating a valid all-zero IPv6 address as invalid. The author comparison passed 2,308 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/netip/addr-fields/review/main.go)

The domain contains reachable address states and sequential calls. The tests use raw byte zones and check the value returned by each operation.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source changes only IPv6 detail, preserving both words. Keeping the raw zone failed the zoned control. The differential replay agreed on 2,308 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `a6c3cf89a5a83951a134e4c354898d33e0c8d8c26eb9a79d720a1766815a60b5`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
