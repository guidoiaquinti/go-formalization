# Independent review of `net/netip.uint128.halves`

**Verdict: FAITHFUL**

Evidence SHA-256: `9be619255b6575343a24a04fcd64733fb7b731d28db3a2be138fb5c5ed050324`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `348adb6a5a293924a04c343b90f3c0def54de98f1ceb05a957bcbf0bd35e565f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90f4ce38628f5435c0c327bb1b8ca866b9f1276c2e42a32eb92c173ba9fafbea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72756746a0a6ebfe5a6d0d1309bc12c903896275587b0a844aae0db2fae76c09`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72a9ac4d788061d77ffa6aae225abc80723120279dab4c9f9068caf626dbde2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af4305269c15a01a6ef6c419121aee02ff659bc6cd7c3d5fd51c0b80133af4ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a1c717a5c04a3fd944daf4418ba1a039774c49e4c7ddd6ecd4dd4a16b435918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e2fcdad85e17ba66ae164c58923e686bf7d92c2138e33085922f522309aea7f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `383ef36ad7efaf18926cd66e737c4dcb1be9ad22c99fa7404372a132da5c09ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cbb35cf236059b36444b110ef2b88d18083f0fa7546f6a6d04867de7ecec7ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47917c87468b599c3dac171a0740cdcbb153a0ea8264628944bb7c7d06fe03f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c9e9e2213917286dad00314084f4788672496dddc987237d74b1f4da27fb5d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d88e8a3bcfec262b9108870ab9cf184fb4d7a6c551f5d92292dfeb9bb9b23a38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc0c8b85561699b780646de5ca8cac2334ddf75354c04a6da53cfacdd06bdd20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `555f66b761aa260e2c53655afd80127ca8e0ab551c141c93fd4cb444ea9d3dcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5b3dc81fc63671cb5cf69c0fa1bb2382014b8cff407f3774a6d994c2b559dbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a5b68616976f9a6345a5ada382711fa011c3095b0379895be624edaa990d6b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c509b28917b9cb9a093d6be02f66ca531204c89966e956dca0a1c6c83f4d4e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c481841c566e013d7a967ecf99906f8fdaf7e9e7de264b7d6178c9631ad92918`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2ca3e6bddf1614580dc48c70e74659e73f4c88c582119d19edf285c02917495`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e40133a1f2e0046faf7a555320c322a1c9170cde8048535dfe09f2514d2c5440`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91134c9b01f75613636bbfc356fe23445a9e6b01acd0efd163c6e6d3d55b26ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `008a2e916f965ea0a13255ecc7001f7b4cbbd7d8e25bb6c2dd7b739179032801`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff0e1d29c3a4f82a426a0bf9103ad3826671cebbc8b36a51a86a1af4410de1b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f30b07b9aaf244b5e3ccc347faa173e976fe019ef42db40f3796c4df92dfe819`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aa3b08391ae95b80ca82fe60afba1c1b9d51843fe08aeaa428eef5df2056972`.

I checked evidence commit `ab8244f` against Go 1.27.0 `net/netip/uint128.go`. The Go overlay checks exact high and low field addresses and rejects swapped or aliased references. Each write is observed before or after the other as appropriate, and the nil receiver panics.

I ran `go run ./difftest/net/netip/uint128` on darwin/arm64 and reproduced 1,796 boundaries and 20,000 cases per seed 17, 2718 and 65537. The compiled Lean and direct pinned private Go observations agreed with the arbitrary-precision reference. Five separate literal fixtures passed both engines with `go run ./difftest/net/netip/uint128/review`, with eleven fixed mutation checks across the group. The scope records panic classification and direct field-address behavior where applicable. Exact runtime fault text and concurrent unsafe access are outside scope. [Independent control](../../../../difftest/net/netip/uint128/review/main.go)

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The Go overlay checks ordered pointers to the original fields, independent writes through them and the nil-receiver panic. Swapping the pointers failed the control. The differential replay agreed on 1,796 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `13abcada619a85112ca1e08f027b489503a4780c57fe33af138a5c6bb86c066e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
