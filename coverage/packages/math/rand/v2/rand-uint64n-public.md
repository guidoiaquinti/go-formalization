# Independent review of `math/rand/v2.Rand.Uint64N`

**Verdict: FAITHFUL**

## Pinned replay

The full `math/rand/v2` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../../difftest/math/rand/v2/bounded/check.go)

Evidence SHA-256: `c83a72e0d9f855549f9f611d714cbd2d3657a117d13829c0c9d5e64967e4e1f0`

## Independent review, 2026-11-28

The Go receiver rejects a zero uint64 bound without touching the source. Lean proves that transition and uses the same 64-bit bounded reduction for positive bounds. The comparison covers 1,536 boundaries and 60,000 sampled states. The shared controls distinguish accepting the first rejected draw, retrying a draw exactly on threshold, and miscounting a source panic. They also distinguish failing to validate a zero bound before pulling the source.

The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537.

The preceding evidence digest was `8001389525208c70fba8e94d26865e32c1351ee6cbfb1a3a142101bef916c830`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `161095380aea74a51e7d6161c70f9f5390cafc488ad432167026e2b3243eac49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6303be3ae113dc3ba159d871f8b577e0adbb587260536d9347f6a53c8c3fb6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a8329b097d72acfeec16c908d62450f51d0e027158023069d186f4295467853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81dd15d69f0b527f93bbd57a01c45f389356de2a447ab0309f0ab24873c6c266`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e223a32882bfd9949404caa65bfa132d645bf4672d965c5d139a2f060b595f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4cbae1760dbf02faa7f95002806eb8cc5a3cab96de50955109b6d558268aba7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4d4381a83a0c7ba3ea3646269cf2c7fe0589aa74b717bf5eeac6dc1c766dcda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc444304f4cf946ddf81388774b23b0147af4f329ea0ad224a66d473f4b99a6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91362a47faa3615e746378dcb72b594ee59e6639f12627b181b785d49422ac01`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7522bf001f10536d88cd094eb72c6348be38d018330b814821ae7ceb8c31e747`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74d1baff9f141863227e7860ddb5ffa0332e8b5fe1450a66a453e2c7ce66bce5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b54d2d36da27000a0b9e93ad61741cd6b8e0f2634b2288d6e12f40b504de56b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6f6b136be30101f1ff395036f87ea8b4702625d52825a2b0b762673a4ca66a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd14954ca9659cc297df0139370335b79e2c4ecd2bd35621676dba4c98223c04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85663e554498411f3c7d74e0389f64ec36af6397e572090742044b42427a78ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d1b2a1daacaef7efa35bc6ad5ccb90265821a472ff8d0ac4a97e781747e9349`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68078c4e4ed405143d6457e450c6e4f8073b8f4022b12ccd18e76de1870fe13c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f1961bd367e28c53ae0a8249cf8989bf5708a6a08fc9bb49fcad52e61095b5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b67e8ff82488e2ece9ace739ee4be381bbf7e08d027e0c387e8fa05f6f26975f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10918c4d487e6fd51865d60443d21e8b177d2244974371c8fcada93f7c8b73ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3a9109f2082582ac39774788a9892be2c7c4bfa6d3a8c5acb9e191dc1be3899`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9ef0b7554fb3aa422b3e0c6f554393fe540957245f8eb7847283aefc730a10f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22ca9ea52001f85140c2f5b090c93d8ff2b03e500ed750e4b4dd91dd21e139d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd9463be56050808ec46da2d8b527cc1849a04060b04eb594982580be4abe202`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fb2e98f9ec72852da513af3891e94ff54635ea155190de1386bd5d9832b4630`.

Zero panics before a pull, unlike the private zero-bound behavior. Large unsigned bounds and exact threshold equality exercise the full-width scaling path. Pinned Go, Lean and an independent big-integer oracle agreed on 61,536 author cases per native instantiation at seeds 17, 2718 and 65537. [Model](../../../../lean/GoLean/Math/RandV2/Bounded.lean) · [Comparison](../../../../difftest/math/rand/v2/bounded/check.go)

Eight independent native and Lean fixtures passed. The shared control rejects skipping rejection, rejecting at equality, undercounting the exhausting draw, and treating checked zero as a valid one-draw bound. The review used native 64-bit Go. [Reviewer control](../../../../difftest/math/rand/v2/bounded/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
