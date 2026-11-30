# Independent review of `archive/zip.headerFileInfo.Mode`

**Verdict: FAITHFUL**

Evidence SHA-256: `bd092739a7665cd7873b01bbb859784b7bb23246110ed6b9968deff1d341bb8a`

The view reads Mode from its live header. Returning the mode observed before mutating the header fails the fixed control.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,521 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected nine altered observations.

Previous fingerprint `fa21c1f3db8c29655aa8b48e970d9cf6b61d7a5a945d320dc71ab7ed24a6c1b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdfd9eaeb68abec348a4954b20f13e2ad6f5204619df03eb1f112206cc11aff0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `176031cb1e871cd96fa7c8c16fa40597a0b76bb21c04eabc86c430da7e215615`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9806b947bba16e6e049131f53ebff0dc2413bf14b30c67c2be3b41dc0cb84491`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b84afc38f0762df5758021a1909590cad0a3a85e47d60065505a346174d65a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75545c65b3f675e6823065969ce422301b8f4b1bfe7459398ba66cf9ab44b5a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa10583171d3b359c1d29e0a08a70658cdbcc36cc913f6a9a1d0713c2468abcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `114f6e093184624df4fced0d7c6069039ac2314235f9db2fecd3ade9a59f7fd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a370b24bac78cc7a3c3e4d8d60999c84eb5bc956101d88d9249a586c222af514`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0cd65b093cc360f327f45d6d41e620e4ca41b1e861f864a51be2fd332d5f1abe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4cf5d12cf43e1d0f267dc5c4da04f0396f6d12eca0b3e6cc1a29ab9c7f1528c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b66ab42d53e9c514b3ed1384b55cff91b0ea9d12ee938077b71fefa478b613cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `913a0e19f12d4035a6130760fb5fe7c27b5785527e8e11a28bb86e84f2dc086e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `232e2bca6e3b96bf173ab0292cabf23ee7bd7ecb8997f25cf993903f9f1dbc95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3bfe9a31780ba6ec5576aca80075984f355379ed63a223dbbe455e4ec0745f9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f08c69ccea7b25854b1919d5a045651770e8e692e66bce09eba43fe6663b5332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00f898a6461b0b8ece821589e64ce251352a8ebcf7fafdf6a470779dc9b948d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9938c69d7835065da8cabca6520105465bd523652587c1bc64ac5452d0c0840f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d2506cc22af2e12dfa34cd19cab8ab700555bede41eb80cf3fa465f2df43c6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a69ccac022e21d3f851db38354a7c51c38677563be61f365414ab3018d511257`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78777ecb45d93ae22c6b90068f3b77912a10557457b325bdc1b40a9692eaeed5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fea5d6e92402947ca6c73e406d73dbb4186a2ae043aa46bb7e2c6e83ba7cf585`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f1578c9aa694284e0325109eb3615a2c39463c4b521e3ef4e7380d9ecfb2417`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf51e631940382152b20e930ca92fd53e482d4e4d939bc35b9101f515036c03e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `409890fe0be775ceb632ce99b605d834eff97bce7a638f130545e68e222ca171`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e47bf5e5ec434fb2730da24c2910159fca046f3af9198ab8fed61d7a8d5f2fa9`.

I reviewed evidence commit `f8984ef` against Go 1.27.0 `src/archive/zip/struct.go`. Pinned Go reads FileHeader.Mode using the current header pointer. The control includes a DOS read-only mode, an unknown creator with slash forcing directory status and a Unix symlink with a trailing slash.

The pinned native and Lean comparison at `go run ./difftest/archive/zip/header-info` passed 2,520 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Six independent rows passed with `go run ./difftest/archive/zip/header-info/review` and rejected nine incorrect outcomes across the group. Native checks update header fields after view creation. The Lean identity model abstracts native object layout. Nil header inputs cover FileInfo, Sys and Info. Field accessors are scoped to nonnil headers. [Independent control](../../../../difftest/archive/zip/header-info/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
