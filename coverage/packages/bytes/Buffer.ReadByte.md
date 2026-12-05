# Independent review of `bytes.Buffer.ReadByte`

**Verdict: FAITHFUL**

## Pinned replay

The full `bytes` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Bytes/BufferReadByte.lean) · [Comparison](../../../difftest/bytes/buffer-read-byte/check.go)

Evidence SHA-256: `315c27bd4fc760f50a795a559fd48cb3d62fd6cb1e3b8d130787e5377b0461f1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ecbaec10dc7b39a20084ab55167cb4655e98e8657af6f361042ce9b97595ae55`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `28075da911e81879fa821ce6cdec19bbb521a168eb3e0496b0e7be3a45c4d29f`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bae34d64082171eac6f462bb9fd7cbbd625021cfab6d7eee9797c0ff112c9911`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4e2e4d97e25aca2ac523af2133b9888337003bf4dda2e57ea9c23ec608a640bf`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bf0848fe2f1b6a1c0f4832348c1b7fcef3d1d28fae4dcdbcef53505f2e970c98`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `9c89e84ab5ac062cb27e20b3aa65e8c9a5de812d7fbf661512bb6d28525bd329`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `dbc1549980fac550a9b8a4e3b1e4f165b2d6e0e610eb0fbfbf5917f4b7947879`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `2af136fd8f4c755ebbe82ca1c0b1cf972cfcc52d23c524b327f6dc61c8ccadfe`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `158dd6aad73144424c480c0c779fbee7bd2a209cc17ff7c0dae1618a9e664af5`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `831f3563c22a7d194a0e0b7399177f339711644ed9df37df98bd608e79842840`.

I independently replayed 3,121 fixed rows and 60,000 samples at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64. The registered control passed. The reviewed model, driver and control match the integrated scoped files. The fixture observations and mutation results below still apply. Previous digest `43f9f0e9fb344a0c4e31bbd680f74ea927dd408c3142fdd121a0addd0fcdf818`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e5c4fb3406457584580d789678c1c190b1c7723b0d8d88a26ff1e5cee765f63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29042c661e87598a8a5e92ad58fb8f18f3fd96ef4c94aee67aef0a9ea8f0cc4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `650d91546835bff90b7c8bec442ceb15e86da2765db68488449ac075a9fe26f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e46d8a5acc11de3e6dab05f6fe699823c0832348de6983c78db5e3fbdac5676`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bef9ddf353cf12cb19cd6bd85de14e88e44be74c79a2e147ee0786af06a071ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0b9daa6846a924b0c35090aa1aac45cbddbe141553babd01e03c120c96eb45f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06c10be734d5dbcbc30659d7c2b3d271b8932f4a0021cce235f4b7faf25fa8df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f0df51a6b2dd00689677ad403953ab00cc98885dc12ade4dfdf392d2781415f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09c9bcc7da088dc5c14defd7b06fbf01b87719663ccb899043b3297c1165fe24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aba3f69c64dd859feaf8c430695c6089fedd68322d73cca82051a3f892fce8c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ce43192cfd18722ddb0857de8d689ab6ed7a00eea3ecb053509e45c45efaaad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5db5eb9a91ac7a120a418e0af1525d92da0e453049ef91dec14f6f98328a77aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dab2a59d406a96190b2a0ad9e438258763e1da566e6074b06a2277a2f75cd965`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a157e283ebdef0a955e8a3b6cc8605bb8119be105beff328691b5e3c99053d3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f422d1dacf1b79c48c31477041d5657aa19288e7fd455ac33ebc38879af54e6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ce3048239c0720b630d2441b6f9a0b50528f457fd37a46fe016145cd9874fe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ff7db020d09becb0620b201cf75b645c9fb27706b45ad970d7e2c4884478679`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fcae25b7ffa89b73b5b9c31654f9e534822386afa158a4050ccd8e381dccffd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f3afc3216f3e2428c7383076e968c40d57caa92649af2eda04ed5059d1e95eb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c71dc505cfdd24ec0fa288dc1477b1e538fd2fc0c5f13d4dedb002d46a010bd9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91d959a197f4cd25a3d2b362de42fe144b289d7ea1e715a995565dcc6a371789`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b758b6e9d55b895629f7f2acb4e3a550ebd8d3b70207ae093723798fbf43ad7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f28648f39d442264d0e89d69eb41c465782e2caa923e8ba5dcaaf86e8c93625`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85c227eae170b3b749392ceb217fc6fc210e07f365e1ecad2ff829e881914630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ace6b723f07a537b6f61297c9b71502cfb9b467f1fe1e45e844af3bf4c1b4f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c9e957add3786866e1c0063c36d22d590f7616733784b5bcfec2dd314c9d4b55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab0e9f20b7dc50857aa2c878ce6773c4fe3cd24a2eba24e53f95f76075086997`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f77dfba82817e7344f26947d66625f7866626a05fda78231ca31e57a04884bc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1d2b220ccfdd6d55a536560279eb6f989e018f888a655735f1fc384d8816ab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8ccc5f9a966473fca9adef05a8a5fa6595118b2e60eb0983c05ed4c1625ab18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95536a9ec6da8fd149bfd6874644c96353ca5dd03568a12840e66e816d9cb5e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88049254555d298b84d31c50e58387e9ebd1ed933a65c2f6b3ad753deacd67f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da5f91be9b07e8a2312783f3d22916a0502a8eb7694de9bcdce8cab9e8373045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1baf9e0833c4e3a99331f6470e3d5f3bb0e0a1ec101cb078183712d3762123c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52c6e433726d9fb9e7b10ff38525e880568d5ceb7f9d449d73ecf5aa7ed72213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a8da6824b1be1493d84305b89d9df63cd7998c949620afcdc965d4abd036712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f55a1651e0056da9d0751fef1de286d13e0839e2d57ef3253224bfe3fcd9174`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35f21e782706fd379184571aa34b44dcd2bb21220dd461a5adb432505742a0f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6256770bb21fe1a3e73752218fe486eb824dc317efad6e9bf5bdf6673f5dea46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77be506c29e0314c63bbdb8aef00447d23824887c3845f47f382b2b1c2e07d63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aeeba1fac71c73a03369c53948cee60300c5d9e18f564ba4bca26a963c07a2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d266b2f7d6e842c959f8c3c3dfd9dbddf872788e0599a3da0806a87eb72480b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8b5f85b892e17f6ee626744cb7bcb15c26cdc7b83759c5a5df0a41a1ab5115d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a411bfa63a3961a1b04092bb23dc3fc7d392c68c82c6596ea6a7dde6df96684d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2d76837a54a98d4efaf6800bc32a004f889fcdb1a864a779aaccdeac98d033c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `272e93ad03de97254870466a2b8965eaceb081d6deb04a7be81a7c568ee98b64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db68c67b2246a9db77ac77fb0c56b9caf60462f36b56b9e6f538fd737d430e69`.

The pinned method returns the byte at the read offset, advances by one and records an ordinary read. At exhaustion it resets the buffer before returning byte zero and the exact `io.EOF` sentinel. The reset frees the consumed prefix for reuse and preserves the backing data and storage nilness. A nil receiver triggers the runtime pointer panic.

The direct darwin/arm64 Go and Lean comparison passed 3,121 boundaries and 60,000 inputs using seeds 17, 2718 and 65537. The independent Go and Lean control passed 11 fixtures. It includes a mutation through an unread aliased view before the byte read, reread after UnreadByte, and ordinary and rune histories on both success and EOF. Omitting the EOF reset failed two fixtures, retaining the old byte-unread flag at EOF failed two, reading at offset zero failed three, and setting a rune-unread flag on success failed five.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off CGO_ENABLED=0 go run ./difftest/bytes/buffer-read-byte/review
```

[Model](../../../lean/GoLean/Bytes/BufferReadByte.lean) · [Comparison](../../../difftest/bytes/buffer-read-byte/check.go) · [Independent control](../../../difftest/bytes/buffer-read-byte/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
