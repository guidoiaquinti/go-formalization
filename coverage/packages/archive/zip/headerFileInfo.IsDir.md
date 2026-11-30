# Independent review of `archive/zip.headerFileInfo.IsDir`

**Verdict: FAITHFUL**

Evidence SHA-256: `364a5d63938c42a046f00db33e5680af59d21252b61b570a6e1b75431dcfe7ea`

The view tests ModeDir in the converted header mode. Its observation therefore includes the trailing slash override.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,521 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected nine altered observations.

Previous fingerprint `674c2adc92b706ce2f9e0f1b0a582d8a0d5952e7ab60410d0eeec9643c865638`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ee59b769321a13bc49de36ba9130bc61906ceab441cb9cea811ee7b6c410c28`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1939c7230237a911fa19bdbfb2ce22ee69069ac91cf9e345d56e5ef03f8042d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `493b929febb4fcf4acf65b52a474dfb5d67ea01bb965078a0649367dc9a92403`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1c91cd22753eae2d7329293383ecd2ef44190ae1aca4869c0a794cd863d3b65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c7a23ee75bbb4c37e053c345edf2497a944fb9b914c28e7ca75bc450e191cc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf30613ca5abc43e974bcbf0408f64b127583a55d26b1032eb1c69ba16960b65`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acbf1aaebbb514e635094d653f296404ac356197776320f5d0882eb0f1bfffc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6597b071f17addcdc0fb0ceafc221ed31acc10949f9034732167f39271c3f420`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c92cbad46160de91886775faef3d97d03e0d4d351750bb7bed0cc44dd42b5e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bd2025f0babd790c100760d0895e04ba39ae0a8b4016f2965470e8d50fbce3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0f9dedc5a09904bbcf6f58f847b0666a7d30a0707af10c80a97e98a0aec7275`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb3f814f4a8494761f8daa69859c1b9a272839cff9aac6052909a8e4c930b6d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b4a4c8bb57f6456f3773fb8cd600b684a242b6c7e617299f3a790123ce41cc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e29b750ee8d4782356d251dff27decf29ca0266b152af4fd8f6df1a9da06784`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb2dc1190d05dd4af643f7dcc26ef12a0858f666a3571895424d0f3cd2ff9741`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9011ac09c853b9f69b4d073e6dc671441bbd86e21fa36d04bbaa1a0028ae99a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb515d6879112168b83144452825d871c889cc8ff15a7bb06ea8cb4758c97a87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87d8d0f089c1dbf631f63bcb12133566a814cdbbe1eb0f7c5c4471131b1a7ed7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8951c3a55e0d92db38ce51c1430967afff3ca4b50a99ad806abcc33ab8258ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a12808b8d375f141ab256360c1dd391b3376e593ac5ed357f86f0fe3c5da0c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `732e449740caa3ce9aa4506baa5d8e1aa7a111a389e961a121e96fc07b472465`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1093c83c312672835db6943860a5bc7e864f193d73c61f1284918bb8ae44347e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ef2f4ed430e1a37dc228e004d229b457c9dc3bc245c3c4e49bc8317bd71c808`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `727119a78fe31b1a1a4963c346dec1a6c973cf1ce0a816bcfc82bdb4e4724969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdd6407e3d614df03860f9ed73cb07142817275a8e88b650400fbb446fd37de1`.

I reviewed evidence commit `f8984ef` against Go 1.27.0 `src/archive/zip/struct.go`. The method tests the directory bit in the live resolved mode. The source's trailing-slash rule applies even to an unknown creator and can coexist with another file type bit.

The pinned native and Lean comparison at `go run ./difftest/archive/zip/header-info` passed 2,520 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Six independent rows passed with `go run ./difftest/archive/zip/header-info/review` and rejected nine incorrect outcomes across the group. Native checks update header fields after view creation. The Lean identity model abstracts native object layout. Nil header inputs cover FileInfo, Sys and Info. Field accessors are scoped to nonnil headers. [Independent control](../../../../difftest/archive/zip/header-info/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
