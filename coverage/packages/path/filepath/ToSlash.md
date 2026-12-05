# Independent review of `path/filepath.ToSlash`

**Verdict: FAITHFUL**

## Current revalidation

The equations replace the specified separator one byte at a time and preserve all other bytes and the original length. Windows remains a modeled profile locally. The pinned Go 1.27.0 darwin/arm64 target comparison and reviewer controls passed within the registered scope.

Evidence SHA-256: `a84ffcede0c8009030266c9823e9109c2eda537a0c376f5f86ce7b1feaf6d2dd`

Previous evidence digest `c0b15815c03122a43a1247543a040f6816ecef995414ccbfcd91d6e54c3e105e`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the index/suffixarray.Index.Read evidence and other filepath controls entered the tree. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `b4ffb541d7ef371026dbe00debd12b0193b594b79343592de4c4402a034fe045`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged after the ZIP and URL additions and the two other filepath control updates. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `992c2dd200c24b9ccd302d02db9c5f5d0b84de7ebdca31926796472215f4978d`.

## Independent revalidation, 2026-11-28

I checked the shared update against the prior review inputs. The evidence for this declaration is unchanged. I replayed the relevant path differential and reviewer control with Go 1.27.0 on darwin/arm64 on the combined tree. All passed.

The preceding evidence digest was `8b7278dafe705fe44d6aa8b7a4357c6fa9654ad8af172b1a28eb520ae0319516`.

## Independent review, 2026-11-28

Go returns unchanged bytes in the slash profile and otherwise replaces the platform separator with forward slash. Lean proves identity, the byte step and length preservation. The native comparison checked 520 boundaries and 60,000 seeded paths. Cleaning and sanitizing malformed bytes failed six and one of ten native and modeled-profile fixtures.

The registered differential and reviewer control passed on Go 1.27.0, darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The alternate platform cases use the recorded model or portable oracle profiles.

The preceding evidence digest was `3316f45765f68946c4538f9dd577be8f52122eebe637b00eeeaafcadcba6c79d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe97590c59bd804b061a60f59e54dfb51097ba32c63e1adbb32c9e95f4a2ee14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e9d634e8d996e5bc4aa4434f3c466d98a5b02e9361679ca1c0334ce48009bff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6f0c724d0d47451d87e95ac90bd8f9cab6d0f237d1d463c6c1ea02ee3e59df9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a250213fa60f3bd1eedaad0039293fc5999daa300791fe547e43d016824a8d1a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `321357d30665c80f32325fccf8d4f4b3429538c3cdd4896e745d0746025b08aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a4782a10b0ef38bee954bef6df647daf85a7612af26df2c69785c91e6bc8102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3474a69f9523603cfe7097d11abf855f9a7db8cddef3959eb70021b93393ebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61a4514e4d1cd02477c2ed10449fdca494a41033a3c8d54441f0cfae9c20d1ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68148e8e2e8b6eab8b0595ea37f01fd85219dbdf12fd40173cfa963e4b59ce1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1c68b29b4f3f411a864b449fe2d3f666f1aa76993d3849a63af4ad5989104ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12eecae02b2cdd8f7659ac2705f9fb3c073ebd73052ac5bc441a55c495352073`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9693d35be4ee69a014701be01b47bc88eef426b3cfe8a340cf3d8a1603e22f7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22617edea9e609d6464c0740ca0dec307e57f448bdd7a2d5bf0e91d9601c4f66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `407c91fa1893de22fdc9c44dbcef304a3f2e9f2683190213ad6d06ddd8819add`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb4b7969d754d3e0b2454344febda4271d4ace3b0e9701612b0f43c21f57015e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e77665db555adb4347f7ce39fb716184a7b3fa4518e4d67f3f8763bb67a9bd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `beb0160d5181808ad5efc2aa205ba45ba84d00ff1a90c3bc410fc994a9984aae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `96c5f4c590dfc07510bdf773a6cc3935d11f46e9002f96aff5b4ac891ec4e110`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58a28572f86d1e6942bc11ee1ddd031947ef50c869a1da6627e4d6cc5abe9573`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4203cc86710db6079618938c83559bd14381fd5bc0de9c000ee2c325640bc84b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed6cd13567ca24590a9872125ce51a58524a4111e738c753a6426757ac7c7c3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c81bf1349947ab44a4822e0a0e013806292cb6226061615b223f860b7f37804`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0daa8736b99fc8885ae91503cfd0cf30cb16946345fbef002204cf6bf86d37e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b49a4c9e5eb418b3212c26f8c173139510e36344ccf15e1cde38b1278b1cce8a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9b6685f9c98d374144751df8fb35e8fdadb41a73f455f78c2b96443e3c7a1b1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `154496ab3a9620cfbe76f82b23ce02b1127507ac6d9b5cc01b2e341e35684639`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `412eeca98d56c8bb3fa0c6ab15d9a0a68a45e54dd1a8fa8586c83ed33a2aa672`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `416e34ec05e45500ce71a194889c1caba7f80be36fe853b08c032aa5797791aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa6066eaa5cc9a8c2e4d2d45bf125ff637e95df60cbae5afdfb83d71dcf01f01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01b91dadebc47cc864de93bf55566a665cc74f6c941f565233173782fb3ca9cb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9353e66e83e4982ad619a911564cf6325be80829224a478c41a7cc2e3a651d33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90250812c311cbd7843591836acd74d83efbe123f2305052b5a5f31510d54394`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `993f3cd923ba8287e154635e90a9f8937eaf3f34dcf23217509e2a82342a9e99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92f2590be871b5341d824957d225e5b23f38db1dbd2d5229c5f6ddc55acd88ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13e79f0b125fb35ac4f1a23da0d6a3cabe4a8deb7cc5cf6f01b336b127160ad5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98dd157ecc8a79cc4523f11dc5747080b8725badc3d02a8a1cbf1151fc151bc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `399a9aa13de623e6462df901359b166b5e3c39d1cd5a8b07a847f96a98e84373`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d12b89145199c4f30b2eab71785dacc4e8bf86f69e271248ab43c5c8b13b014`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25b8cb0fab5cf13262cf96b0b37a85172a275c2951d2e1c13cf3e6ee9d930adc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ee8511b45fde9787c130f52657a03c735f56345e0edd174e20d7ae50304079c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f3e6051008e22a203c29ce70faa394cdfc47ac547f64150120f3529fe50331b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6163e2373df0915a8b007404154c320ae059dec0b1a073729f725d53b322cdc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7de4f4a4d0505d34674ba245230e1a04a64b58aa300fdc8b4037464b8d012a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a94b37ab440225466020d064411a033db67cc180a1e012b5f75170eb292257be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af8a5882ebf7419a485a17045cad5084715a4c1fabfaabe8a23c5b6661a16c9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30ac8f7b13b7549eeaa21149feb76c15cc8a65b43d1855464a76c8857c174dc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93ec05c13668b12da818c553108c1366dae94915632298ac64b1077596a2f452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4261cda5220b66aa408876b9d32a6ac90d6b5261cadd9b375031e99d619f4b20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8226e62be076fee25102b07e52e5172aa4a6ca6e5c171a318a8fc732624da544`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09c1ce6e8116bd917c9e969ec8e88d5fb10becd4747f133caac808c393666ae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4f15d12c258c83bbd116249946c01f2348bb4acd9836dfd2de5dcbae0cdc253`.

Pinned Go 1.27.0 filepath.ToSlash delegates to filepathlite.ToSlash.
With slash as the native separator it returns the original string.
With backslash as the native separator it replaces each backslash
with slash, preserving length, repeated separators, dot segments and
every other byte. The Lean model proves slash-profile identity and
length preservation, and its byte-step theorem specifies the
replacement. Backing identity is outside the returned-byte claim.

The author comparison passed 520 boundaries and 60,000 samples with
seeds 17, 2718 and 65537. The independent control passed ten fixed
darwin/arm64 fixtures against native Go and both Lean profiles.
It checks drive-like and UNC-like paths, dot segments, repeated
separators, embedded NUL, malformed UTF-8 and slash lookalikes.
Cleaning after replacement failed six Windows-profile fixtures,
and sanitizing malformed bytes failed one. The backslash profile
was checked through the explicit byte oracle and Lean executable.
Native Windows execution remains open.

Run the installed control from the repository root with
`GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/path/filepath/to-slash/review`
after building the model executable.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
