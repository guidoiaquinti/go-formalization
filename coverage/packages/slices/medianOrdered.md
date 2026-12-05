# Independent review of `slices.medianOrdered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Median.lean) · [Comparison](../../../difftest/slices/median/check.go)

Evidence SHA-256: `af2c4c1d63233f0ed6e1299b839391337c302b55a6deb38ddf57a5265b5df5b8`

## Independent review, 2026-11-28

The source uses three ordered order2 calls on indices and changes only the counter on strict inversions. The native check covers tie handling, counter overflow and unchanged input. The shared differential checks 17,497 boundaries and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `41a2239dc64acfc17535ee547891207730d5fcf56ba3bdd521831e5f58e4c282`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74c2c65485434d830dfb2fca8f9294bd0874b83238999899de5ad0c214c086cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df71f0dc3eb8ee8365db004bb8fa22228027faecabd00d8b4619cb4da2b55913`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9257aa4030342762d8305dbad957265b515779df67623d02cf26eec79520978d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f984ba7895bacd0bfc558c80446ab8364b96a798e49759cc9c6810b3d4a577e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1dcf569bb80c369b0e99ad3a9cd1ef34aec40bdbc367808b89c08112c4e83db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb670a6482182fd4dbb0002f8899cd2bb38b739f9709227bad2ab1dff893de9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d1f3f7b70498094b9dcddda03e1a4b51e9dd0a1af9b7c1802e01c6d4368d5cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9b08eb916d911e0936e49e182934494742aa9f955f94f65807d042b6cc9a70c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f38e322a2d70d4d2fac75023cd21ec2d0833256dc64bd222c010d9a7006c9d74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dd85a9b39c979b6215a137b0278d8c4320b15aac3fa0ef145741dbba182eb95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59e3db843f6c20f7453625c2f2b61cd2feb4da5f0ce171d1b680a4801c86ec6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7cb1e40ff4ee061e89d7e01da6b297a9c6ce72924b00225955400ced42141455`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c089cd66a7afeebd5a415fa6f529951cb721b20dd97258310964c2b4976122e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5fa313c3c9db294eaf22402b05cd64b9eba13fc1b00d4c21831d9a782ce3970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55480276c781b80f38a64ac01fec1287191d1c345bacfd15604492ff84906f41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72a3c5c0db29c6ca2e78d1347ccd33b00fb09a74908a60a8a1de837459e30ce7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ab0d44b619c71dbbb05e7d06a2adbc8f62e94ef3dd5db3f8ca7903dc7b9d158`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ba0f26f863d99293f9d7e68bbc597e99f81e50360064b22d7e5ebe400ea65c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4dd345918833d4e0c735a35bda8615ee89b754596a4a904e8a45c185b511f8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff0689e75e7d9571c6e27f7e60338d5ab91e3c2004f5f10428674e0ef8cf2ba8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94ae9f270b37bdd8b92636c84118846e53bcbb65301ae4d1bd5e84bc63861843`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46d7cfc0342941f2e7ee9548e82104f180387e958dae72a5ba7ab8d90aa9daf4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ef2c8c132afbeab765142c2042e34b499e69ec61f231af521f05bc922d0ee0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cf9b3ff3e38d7136bc473af4560a34aec993c8aa816ac9efb84807a6d94fc38`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c2008370e21a9bca277baf833653a76436bc44c8b2cd47714864ebfdae21217`.

I checked evidence commit `ad94719` against the Go 1.27.0 helper and its `order2` dependency. The returned indices from each pair feed the next pair, with the second index from the third pair returned. Each exchange updates the counter before the next call. A callback panic stops the sequence and preserves earlier increments. Each adjacent wrapper supplies the original center and its immediate neighbors. For legal indices the backing remains intact.

I ran `go run ./difftest/slices/median` on darwin/arm64 and reproduced 17,497 boundaries and 20,000 per seed 17, 2718, and 65537 against the pinned private Go overlay and compiled Lean. Five independent literal fixtures passed each declaration through `go run ./difftest/slices/median/review`. Two negative replies followed by a panic preserve counter 7 from initial 5. The callback trace `20,30;10,30;30,20` detects an omitted third comparison, and `20,30` at first dispatch detects forward operand order. The fixtures also distinguish general indices from the adjacent neighborhood and cover nil counters, ties and native counter wrap. [Independent control](../../../difftest/slices/median/review/main.go)

The native replay uses valid indices and neighborhoods on int64 slices with native 64-bit counters. Arbitrary comparator mutation, invalid indices, concurrency and native 32-bit execution are outside this replay.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
