# Independent review of `internal/bytealg.CompareString`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/Compare.lean) · [Comparison](../../../../difftest/internal/bytealg/compare/check.go)

Evidence SHA-256: `bdcc9fe42f73651175a7606a9412ffb13e582974eb08ee7e65e635aab5d65ad7`

## Independent review, 2026-11-28

The Go wrapper delegates to the linked runtime comparator on raw string bytes. Lean proves the unsigned lexicographic trichotomy, including shorter proper prefixes. The comparison covers 67,940 boundaries and 60,000 samples. Signed-byte comparison fails two of ten control fixtures.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `a107b1219e28ab29509f138cc4d03564fd0450405ffb7b956f01bbc60c7e9cda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42c61847d263312309082c660b3ec163f46efa491298b4aca714054e639b38c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdb9d1cce50684521ef888e8264e2b702cb6e42b9666b430d76a98ebb3cbe0d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bae3333a3f5a52666d9b0de2c3472a269654823f78b1b28a58ab69a29e97ade7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b4cb8244fe867ad11d66b455770006859fc7d1cbe9e255446c7b9c7c558e8a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5567880477fa78effccd6991d12c2cca7b4f55c51e0cca0d1acdd496dbbca37e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e51b0230b9830004cffd19a72e5e0f426d0902066aac4008e103be3ddfaeaae1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2fcf5bd507d1253be85c2816e91de20030aa4299136bcf71a615be9ebae40cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6ce650be8b982b6c78270f3230a5c77bb9d60c8a9a49d3a9c2dc1dff9a2097f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f9d1652adfa4f231ad984f6cebc4dbd90d216ac72174adcc744fb7640de9fbcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82e5e6d28e129d77fe0be24fb316d49babdff27a4bbbe19e84d4210fd2244876`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7d823155ab2a064671b8937dbb9ba47ccc4457e0a6e57427253c505fc3f8a1f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a5a6fbdb2c14a1d7c26ad90f635ff385cc8cc3f7047090ae3b14b804304b855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d7d1135303ce087016bc1f3861c5209e472f6a38aa9da79b289120c458f7d29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e649dab19ef6c09ea06d911cff70e30801736725efc900d8cbad427d07407eee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78b735fdc754682f14ffb62075c098c704d4044f75b1886532380a8266d5afa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1249fb645ebcbe748077483a7af47282dc8da0d83bfa87b865f7b4915e2efd8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `559a3668babb7466a6142556bbcf3e45a9dcc6cab9860342043f098d5e1c616f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4062b75bc3dc3d045984d3b52ad9b79e6fc08f70f0b86b138f46c181e1e8c76`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66d53d1da8f688e71a2e285815ce023beb9832f6e9fd821c18fbf1562993653e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `058f5aa29a59a2228c6ed73174eafd49dff0404c3e646caf1aa9aeb41fdae222`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `39ca18b54df876ce4f1c9db90244582523fd7dfaec7d2c73621539e10f363805`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d2045f3bce22e4f6ee50f994b5b8d416ceb081409e74d996d9cc5fdfdb52d97`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56924f307011ed952a2c5c2067eaf92adacad9a58e68013a3d3e1fa7603de63f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14ff6ef95a3e72430b132dc34e6f8f9fc33052c79a249007c9fe16a1ea336d34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc53137b3103d2e1962b95cdb3a75cba8bf9e80604dc8450fd32d11b5684b61b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72f0bd73e7d6e992dc65f39a450ab87f87b3c465e9cfff349102e51242a9e461`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca7639d9da66fe4e455d070d71ff84b7d90a6cd5137e84bfa545f6390a70a64f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8a58a00b72aae7dec4120ac38da06321d91a5cbb750e10c3d33e9062185407b`.

Reviewed 85d325f against Go 1.27.0. The pinned Go function forwards to runtime.cmpstring. Its return value is the sign of unsigned lexicographic comparison over the raw string bytes.

The reviewer control checks ten fixed inputs through all four native entry points and Lean. It covers nil versus nonnil empty, high-byte ordering, embedded NUL, partial UTF-8, strict prefixes, first mismatch before a differing length, alias fast paths, and offsets around multiword boundaries. Signed-byte ordering reverses the 7F/80 witness. Checking length first reverses the first-mismatch witness. Comparing beyond the supplied view would distinguish equal inputs with differently poisoned backing.

The full independent replay passed 67,940 boundaries and 60,000 seeded samples using 17, 2718 and 65537. The verdict covers exact scalar results on the exercised Darwin arm64 profile. Native memory access order, timing, and unexecuted architectures remain outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/internal/bytealg/compare/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
