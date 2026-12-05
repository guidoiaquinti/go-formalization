# Independent review of `internal/dag.rulesParser.nextToken`

**Verdict: FAITHFUL**

## Pinned-source revalidation

Reviewed the pinned source, theorem statements and native observations. `make diff TARGET=internal/dag` passed 15 differential comparisons and the shared reviewer control on Go 1.27.0, darwin/arm64. The source updates line and remaining text while skipping trivia, then returns token or panic. The native control detects dropping the newline update before malformed bang processing.

Evidence SHA-256: `f8f423e788c0235ff0b729a4b975961d4f302a2193f91dc002a38097eafeaf54`

## Current revalidation

The pinned Go 1.27.0 darwin/arm64 review confirmed the existing claim and proof scope. All 15 comparisons and the shared control passed. This includes 23,402 exact-cover cases under the recorded topological insertion assumption. The unrestricted reduction gap remains tracked.

Previous evidence digest `8aa34bde1b9dc132b3c80faf7f7c62c3bae5aaa1a2d02f3667e0f233f6ddd3c3`.


## Current independent review

The terminal branch equations fix the output and receiver state after the modeled trivia scan. The line field uses native-width bit-vector addition. The control checks that trivia writes survive a malformed bang before the lexer writes a new last word.

Go 1.27.0 darwin/arm64 and compiled Lean agreed on 1,089 boundary cases and 20,000 each from seeds 17, 2718, and 65537. The registered reviewer control passed. Both ran via `make diff TARGET=internal/dag PACKAGE=internal/dag SYMBOL=rulesParser.nextToken`. [Reviewer control](../../../../difftest/internal/dag/review/main.go)

Previous evidence digest `684612ef25aa5ec0f4af875e3b5af5d4b267b93e252b5532e4f9510758325be8`.


## Pinned replay

The exact Go 1.27.0 darwin/arm64 comparison and registered independent control passed for this declaration. The control checked that a malformed bang retains the earlier line increment and trivia consumption.

[Model](../../../../lean/GoLean/Internal/Dag/NextToken.lean) · [Comparison](../../../../difftest/internal/dag/rulesparser-nexttoken/check.go)

Previous evidence digest `061b9f3b5d1132a430c0e3696b4415365cb24ed951eef6316c5cc5487edb9a25`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `67eb34b560d7fc7fb0a4454e5a84f4bda6f91e8130dc4f58ffda1da021417fd9`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `4c2c84c4afdc6bbc0458cad25bd464603d5d4d9e5a3fb8878d0384d9f53e0465`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed 15 differential checks and one shared control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `d8423652957bd2ae883688c9cfc4f065a56e4fb6bac769ef3dbed2eb5e394345`.

## Independent revalidation, 2026-11-28

The package evidence and its dependencies are unchanged. This batch adds ZIP OpenRaw and net/url join evidence and extends the encoding/binary endian-read control. I replayed 15 differential checks and the shared control with Go 1.27.0 on darwin/arm64 against the combined inputs. All passed.

The preceding evidence digest was `c93428a4b9899cbb7ea2cbf65dd15d83e6283dcdfa3e7526f6f7c93936a47fe3`.

## Independent review, 2026-11-28

The shared change includes the archive/zip data-offset evidence updates and the net/url resolvePath evidence. I checked that the pinned toolchain, package source models, Go and Lean drivers, reviewer controls and coverage runner are unchanged for the reviewed declaration. The normalized replay on Go 1.27.0, darwin/arm64 passed 15 differentials and the shared reviewer control.

The preceding evidence digest was `772aeab85224c7475bcecff8ee7010181998c4955d0e7e19c144fcc842000051`.

## Independent review, 2026-11-28

Go recognizes delimiters by ASCII bytes. Lean preserves the comment newline for the counting branch, wraps the signed line field at native width, and retains the old word through punctuation and malformed bang. Theorems cover terminal branches relative to the trivia scan. The control rejects dropping the line increment before the malformed-bang panic.

The normalized `internal/dag` comparison and reviewer controls passed on Go 1.27.0, darwin/arm64. This comparison covered 1,089 boundary states and 60,000 samples. Samples used seeds 17, 2718 and 65537. The shared evidence changes add archive/zip and index/suffixarray declarations and extend net/url alias evidence. The internal/dag proof, model, driver and control sources are unchanged.

The preceding evidence digest was `0af1409ec24b6e9cb33dbb025b8e2162ec4fa12f18fdba9ff7cdd7b1e8ec174a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d753c7ddeaacb7087902b8f1960e9f3552092d1194a95b316b67035e8a414f4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7636f2e4206ec1841f7ffe8b0beb5d4f81e794073fc188f0c128880144d197d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `739be2608e287fa6c4f4c29b9b1d0eab27fa5fc3cbb82438430913851830003f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ad316e0f2244a5aca4352337914093436338a8caaddf54fbcb73a66ff3e425f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93a097881811d2837c7028916a510b04ba178ec01dd94d41c8bdc5ac9bcaaeca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac959dd48a933f9453fc8b53e115f7f58729c203ae11880da226552521129486`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1fd3e848ead24d85ea761dac6df1fec71b56c1af29bf2733511aa55a079c138`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8ce1d682fffdb49fb7a9e017a95920e44d90fd670d715940937731951bb0998`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8812d23e8d6beccdbfc2d3ed3981010749429f639991bb9c3d67225a37c70ae4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ca2e9a63259d93648123b153787fa48eaec7ed8971b11e408d66c67c5058a7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2aaf125a566fc76e63ca01325a0000034ecbaa00348139ca9ba0ea7cc4193318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36ab54965875e91f46dd9ec40c580cd581e9cfca32cf64eebaeca2d00f932018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4dcdc5f469875d7df1eabbe261bd6f3e2aed0437edc1b2456fc4085bf86eff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b02ec67de1a9baa844f86e33789886a8a15bcb7d76727ffc06c57d58396ef99d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b919615b2b8b796a63c323a6ba9dc3cafce2f2805be3d690c7b62d6a99bc8035`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b1e80b4dde792dbde979fac0073b3b256c72182330657c2308fdb2b2cfc710b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2de738c710f3eb48c49ed691e97d9e840e682616d375bd071b49a852133ed72`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68c5f836266599aad31c4c4ac9009611fc49c21e1fe14662d438f29028ecc4d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d740ed1765e247a2028ffcfa8976718b9c9e691ec3142085a288bf672b5b42a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a7b000d59a9766f00529f10dd7840bfc492cf3a38aa61ffdc8480bf499834cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d3c9eebae5b2769ce49c2ef71e468b0ccda85c149cd376ac657de4d4695ec6f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `048927be0e6af4f80db36209d0e66a7022055a4214be20e9aa1010ea073c808b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d24981a78a89f764a78fb34fd76567f208d7b1cd12acc1fe04f3686ec3c3f1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72d2d578e8f6cc0c2b0474dad539ed88a3940c3a7975cc955d755226a48e65b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14a1309693a2b99d792ea69030bfa77e5bd2da540fb2cd040d5da24f1b3ba2ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42c09ab06ffdea1c9b4e8a2044a7daef2808cdbb8e3b712c5fb6a00bb42aeaf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31e4ca07dd8b5be3e2ce7cd8e6f4576f508ca694de542ef5a5c2f2173c63354e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dd81e4cbfe67e0cccd1507fe0d3e3abaea1ac59701d7ee32fdee117f7d095b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94d82ecf52ddedc1cdf3f015872052c76cf788f17fc4939ec06fe2e0baf3d040`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c77aa73e29375e4aad8d0c1bcc1714b72a7b96026d596fab9a9056a18f9d12fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfed9753a13fdeb1a650a470d162cffda4466baaf8d6c73dff830f83b858352c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd61580349ff89cc38205d49bb4b5ef989ad2b1c31e3e72d481a785c3feb9528`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `44cba8b0ea7f4a7bc432dc5e64108c68815d653059bdf04ebdbc58f0cf73ed98`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `503c4fe7cb36fa279d33a79b86d977b23c058b68a4f00e914ba1a96606d8acd5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dccce8efe0104490ab6c5b10e269cf9b871cf755ddfda9209eb74ca4ea2079fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b01f7fb9d0a0ddbdaac72681453df8f8ce80f5f6fcefa6fd8ec824c0b5522af5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1fb6ef104b567e445058d3a9a47183b3215b27207c5fa1045c0c562023e6376e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56fc79ba011def58a62a33227dc055793d429949fedafa53355199e458ac6e6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55395151e941eb5639430b4a7a58cabebc2bc29051dc369a798807dba51adadd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7a14b6301b29ebb4813d40adc476e1ca851b32f29ce7552c910d2a809e6bd28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3231be8c82c0cd07c7b6961b6b02622879db1fce997bb331df83b7c152f0300`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e36ba8a0f1167eb9134360131f5737501751e1dbe2eeb4323e7fc63cb5e16a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87cd5d4f207b0c9afe4476f1b56a5ff8a8e8affb32ba655b9f027817d111232c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cb8fbb62783310f5f93463c302b973ed059662c28256bf7f936565a8f3af47a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49ed00f47c03446c382c4a729dbda40641913eda24faacbe465810f7b05a90ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `440b9cbd556f083f283f2ae0627b3d71d801644c98909c2133fe05e9d4ed47dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d97c1c327a9952117b6a0efdfd7fb5dbd1fbc1be29c3e40482b3975fcd842c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c7aa2fbd4935319f22398e2329517fdd53ab83c19a6b424a88c8b848ea1b2ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee131c090bcc47947045126c87bde46a020f71cca27d8e666dc63f9fff0589e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `319af816f8bf78f48b68b98b46dbbcda5b61850038e529d5c5261ac62a6f8133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd13835d2fd00f0a83f1b2da6ca3ffad11785648e10f1da277b83dd7a66ccce9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ad298c1ab5d06aa2b1e3f52b2e60f238eaf051a2846d05afa19f80b3568603b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f6a2dc4d8ae5f772a16f15b36d25f19cb24cc89dca224b6220596435b4c96fab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b5277d7ed96aee8bd6ee80d1c24a1a693297d10550d99085abb97a06980de35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca0cc8ec42a915e286a758fbb0b913ef8675f1285c5e578acc98a0be90fa703c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fc9e56eecb30844b829bf59ea1d483341ceed37887853183eefb096c7cb9aee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c26f128f431023fe8a623f1dc77edc0290452ce8a78f8aa76bfc860f9c2a8dc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8f536b487703e74e693721b22e0d0102c4cfc05b7a1bd3b6cdcbd2281bd1bea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a3be220af711662388018bcf61d6e641398c81232764b300699f369d5450a59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2b4207297d1048a15b5cbb393b5fbebbc9ffe6f990c70c8c0c20e4de3e19f64`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77be7d5d0daacc161bb06fb7db6e8a660b65da3cb4f1385002575af7e01c64df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7fb5cf700599b650d235432b95fb2dc97e6a54733842cb2383ffbe9ce7a07b2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50ff55611053d407fba9028146ed572815d1acd6f391cd07cfa3fcc263f3a9de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5fdd063cc8fb02e4a8394d1886abb875cbd4737e2a0115100bb2d9c48c5f44a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87a737c6a33318a4b14d706e65c05773aab2bbc92d580c1838f0310cafbc619a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `384290b36b12bca149700656c20493afe6415602f0acff3178d74631e4c64b78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a19b1c419a26850864dda2e7d5eba09d7e10780a74c3799f515cd657d37b26aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `780f35b7ebf4cb5b718117e772f99add0ec849e7a3beb9fbfc0136efc3f05469`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80b0ccd05f28eef9aa5b666b5d71ef2aa8b862813df3c1dd956a359cb4da66b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0528c2b724fb340e6c1ad8727fda99b36d21f8e42c487d45af3bb77fd1bca08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cad40986f34ac2976d0e8cbc2b3729ad8f1fc449879213d4251099cd6238e417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cb30048ab46c7445c368bf87966cf1195f6e7402f5e486790307df2bdf8e4f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c39135ed7529f434ded4aca446f48833714914c04f41de2d9aad04cec3a0085`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab06eac77094e02887c58409d65b477b276c8005172deb1bd90e0e64d3744965`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e67bf300e5a30391317d10c262607eab290314bd9e590afa4af84c644703c02f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `72620d702175aa3e4ad7ea711cf09a1107a586a1977dce78feedd167e271d28c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0d64d8d350fceef3a4eb25be84a2a3a092455613a4de23387797df2c2c9cc553`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0cf50860aea1c0bf4b41de7c53e669709106f7c92a3aed9c2d86a9fdd137c3ff`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `1f65154101395a604270a8a7bf870d58a2ca2a7b7eeab16871b7e60208ef822f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d53b336158ca5e9e9401b84600342f65c8ba811b15d90c0e54099f38b151128b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d354d22002968e2e01f3a955b749337db8c73dc3bf1c03136ccfa9ea8ed717ca`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9cb592ec867ef6326300012b8d967d7d852f014f9c29fc0623baab2a72371880`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0b9530bf0b510d202ec94d34777a45f2ba95f5426629f67c9138e7252ed82387`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f33094e1394ed8c74defa7e0f961b1bbcd29861185285f5ad31b68dc7ac88624`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `6b8534456b51b214d8c9cc06d92f4945b375a50628bd1f13d4dbde02033022ed`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `c044a6d1603a84f4a785cfd504f0f75e710ac6c010fd883c0c3da52e9ddfd30c`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2cc27825a9abaf2fd1c63f04858556eb8c773b7ad2b4e33eaa8f972d09a9b65a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0bebb0d4c7b32810908bca2fd52f68f5e2e02fd6895c2bd36e100aafbd2712e8`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `05bffd447bf532f25b65f201f3db3883343cfe3fb8b2c7dced23f6acbb1c5ef8`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f0d646ad783a827c1e50a9749c20cd354436fe2d49f644b0f65335a9b35991a5`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e53e839232276a5ce53dbfa580e8aaea49214ff1dca01cd1d0098b8fd53681f4`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `f8fafebfa179d40a503d165300feace41bb4ad46301b45c84588c52045b1647a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `dc2c4bed7de6b7c62b2df8317d5df4284af079405da99479f080a6811964d705`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `873181b926a540c915f13daa6069d9c376480ac18152aba36baf4ac0a87a9d57`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `294b55468e2113c315eeebfee4925def0b5d5ca2b23d4f4695ca56bd3c2c4599`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `4db391545e2103d03c0bbe26ae643893415cc8f9f5f14cc3b5c88de25af869a1`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `2acd2b730b1e407a35f148eeafd21441e39bc3c057fd723c79f180752ec1b748`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `9c24aa72c65991918426bc15eae0ac5742ffb6a708aa68370599d03da5cddffe`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `ed04361df709a57c7d8abee81ae6f0655a06f093c5fd1f4fb6b4f39b9784886a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `617102db2ae4e6a5f156023093e39851c3b337e15a9e87f1e97a856bcb1c1f6b`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d8a7b13e3112e5da62e4e250c9e9c9a7880531309c16d31739bff7da84729992`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `bdab6f2d9d5eddaa1f00c465e8c8a1ec9aa8752a39a21f8e8f46362011d61879`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `28933fdac7dd9fa419f9850cf41f504bee55e60d8f5b6c1e734dbb24a9697d82`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `d297b92d6338e13b4af6b499ba2d9945fb6a02ba358907bfc7b03fb62b699a19`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `93ec8751ff79c74b485ccf5d90da5608f2bab4e4b2e19538fc18b1c98e7c5710`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `e9fc1f35734b0cf347858e8905b51467b37174317099b629e4523c6613827f7f`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `36c6ff8545585610a2ffb55aaca6d3e960e1be2cc23fda19a87a8a89ec857eae`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `67c7b036a5aff2b0818d8356100396693ba71d09572123a81c13d09cbd663c5a`.

I independently checked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls with Go 1.27.0 on darwin/arm64. Previous digest `0ba4dd445f0f80e22862be9b4ec07b9e1e9a79aa85bf9bc5f3e4c136cc409fd9`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5785d815f8de538cee446ab24d3e8923d11d33118eba93ad8c86d2d7e6e50037`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `7148ba1db0e16a23642dc13e4d4206f79547fbc237b852c2219a2fa5c0fcefa2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `0489afd4a96f6e0444d99b649f9b7592b4acff31f18adfdc771cfc252b2df0a0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `a2edb5e046e3b6e558a83932ef5b3cbcafd9acdb4822be98ba77d59cb35ce0d0`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `29d35220d9f5b128fef4c8b4fb4d37e0bd2470c4052467dc169097246cc0bff7`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d3171034e7d5219085561bb53d3bccfbac84f91d5fab9a8de3f7f045361242a3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `17933a57a5dba656ce2fd08a1063e3df0e7db7ac27d4a5534dcef3e950a07f87`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `32db4a87ffed7d0a3b55571b704da0d417cc7104e1ffb8f8a80c61ec6d5e2901`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b38c2e27f42d3855d65e19d89bf677292acd9d089ebf6ba5b9227445d86d5be1`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `e12c8575a6d03ca85ff64f283e6ab8dd7916d67a338912a4df8116441b658cd8`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `6a5edaf17857f52687eaa290e9c9471cf6d4b58cc0f0c80d666ffb17cbeb62a3`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4884d2de709fbe00bcea1ff2f25f3a49fdd4a5dcbcf4482b9fc5b5ec795ff2cc`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `94af6e992f82aaa467399ee1ebd81b60e5624f3fc72d4feaf3366c757ea72199`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `5f75470040e0f112f9a25d2f9e413e762e8f885f5c895b4d33601696a4e43920`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `33bae435360f2ed9d76b3b9cfdfb5af41ed1086d797b380c46884ad363cd1280`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `b7c1e308295515901cd63efc58c441a6f9088d38f1851ef3526697694b9ceaf5`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `cd2f7cc87f71b13c96393c6543654b971ec3badb4faf9831bef8aa1677db7ccb`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `85ba6bc8f996bfcc23c228bd07867548fe3f62a72a07de6f3e0cef0d501c12c2`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `3b39e9e87f54b8772d9d9d3fd2edebe0f81158c5c31f925e3dd20a56ef0df098`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `4d9db102d351e0e9fd2951868d84f644a88c0d7c03741e927df1ddd2101d7d60`.

The independent reviewer rechecked pinned source correspondence and replayed the normalized `internal/dag` comparison and controls on Go 1.27.0, darwin/arm64. Previous digest `d51aee63fcb2e3eaae4f198abf9ed20d41e29c9d401cabf0d1d35df469364abe`.

The independent reviewer confirmed unchanged reviewed evidence and passing integrated comparisons and controls before computing this digest. The preceding digest was `44866bb1fff9383ecbccf7e20967c4afe4dc27d47dfb4d85c1a7a204f2e4b77b`.

The independent reviewer checked the added multi-fixture overlay support and confirmed the integrated replay before computing this digest. The preceding digest was `b54040e02f6b328e5fcb1fbab7e5d2b8d9193856f5f015d2ec5c3a7eca68bc5f`.

The independent reviewer confirmed matching evidence and passing integrated comparisons and controls, then computed this digest. The preceding digest was `9736d4d437a60d5c1144cf2812b06d623830cbdf7296db49770a1ad7c0811954`.

On 2026-11-26, a Codex reviewer who did not author the model checked the source correspondence and differential oracle. The model consumes trivia before analyzing the terminal byte. Its theorems characterize names, punctuation, EOF and bang paths relative to trivia. The comparison checks the exact remainder and prior state writes as well as the returned token or panic. [Pinned source](https://github.com/golang/go/blob/go1.27.0/src/internal/dag/parse.go#L271-L317)

Pinned Go and Lean agreed on 1,089 boundary cases and 60,000 sampled cases on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. A comment and newline before !oops cause a line-two syntaxError with the old word and the offending suffix intact. A mutant discarding the line update fails. [Reviewer program](../../../../difftest/internal/dag/review/main.go) · [Mutation fixtures](../../../../difftest/internal/dag/review/testdata/review_test.go)

```sh
make verify TARGET=internal/dag
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/dag/review
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
