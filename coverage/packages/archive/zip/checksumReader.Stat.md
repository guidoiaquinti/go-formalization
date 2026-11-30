# Independent review of `archive/zip.checksumReader.Stat`

**Verdict: FAITHFUL**

Reviewed author commit `669f20f` against Go 1.27.0 `src/archive/zip/reader.go`. Returns a live view of the backing file header regardless of the sticky read error or byte count. Missing file faults. The control rejects returning the sticky read error on all five rows. Native checks that reader progress and the error are unchanged.

Pinned Go and Lean matched 256 fixed rows and 60,000 samples at seeds 17, 2718 and 65537. Five independent literal rows matched both. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/entry-stat/review` after building `godiff-zip-entry-stat`.

The scope is metadata on nonnil outer receivers, including absent nested entry or file pointers. Lean abstracts pointer identities and the nil-dereference panic class. Native checks exact pointer identity and live views.

Evidence SHA-256: `6211acca5d096070969d6d607fbad7b758cf9e62686e9e8bbb155960f87d8120`

The result uses the backing file header and preserves its identity even after changing the header Name. It ignores the sticky io.ErrUnexpectedEOF and leaves the counters and sticky state unchanged.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 60,256 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `618df610488da64389f9892fe9205f2296f3706dcfa091491b9fedbbacef0a8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a9b3cdede9a1f601fdaad95918978df51069c69697615985bf4db38dca19f466`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ba564d01b9bc9cc4578d0584e6030f75af1bee64615f574244036db80a2e4fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70601094189b013539ed55f5af0f8941a3d99e827d1c7de4332453e365bdf003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80d34f43164ed433a2c37624cfb32a67853a4d2e44a3803065a2402aeb20c5ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35fc7f9be766b540acf7077b83a9c828032a131a2eda9c23e8e217861c4d16fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcab69c40a5ca98db8099eeeba8aa08212f4747f28cbbe25c6fe4a64aa922daf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `074024f9f56d898f165d3c687a9cf5f1584e50d79aee7757c7b49e82c6cfbd7d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e4dff251c36a3ccc0399e4972db56cf473b5e47b0520b742c38560d70fbface`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b64714755e709e0c9792baef2159d9faa391ce452800fdd7375326bfba22df8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `170f94c341e915f2d2fe5d9e310e1abafbe8896553fe6f0ef7c8fb8ee869756a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77556b57b237cfafea527734b3c2b06b8b333d3b835db0b21d64091e51da1f51`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd8d6db999f5ebc24581cc0fb405f92b0367b2d993c90bc1494fe240a9e4e1bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f0ebf616861dd66656da1d20a3e8ef8b4873bcb334d01235ad2d7fecc8de0be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7732a5e8c74204bcc4f67f9d0c2302fb4de1e3f9faac61cc534c9f89c28debd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `454192b581d6c529524a2f0ee1488e3fca51de213ab54c6f69db3fd81d86bb59`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a7f2c75380055160fa776c36f04aae5457a2c93119005810134370ab3d1bb34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21a1b449066ca7e39ef79581bd4ef8b479612b28370ef18b1c9d84ef5d8a2ef2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a47d90ccdadc143bf0ef4c31817275decf202852ee78832c3a629681c32af836`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b59ed94147067ef4e91227e5d03a54f260d0d3be1f1257b890f1ed1fcb980bd4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b61f6535f54471774c93b2652f14c45c1b25a637966eb0bbfba2419540c6d6e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2963f98b8f19eeeb85551bc1650c817ef89afde0e4ff271f5043a0cf3926ea0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eee5f0b30202ae524b48117cac1b7de8b05533f600e06512ff9b0ec6b9ea1f52`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b67b738e680f68ec9cd38e46d1e2ef506d0c2fc948e80d15dda2c26b28cfc9ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e8c54d603d9989f5e2154cc5f5f9a308afeed3e8c8a2722698fdb431b4cf5aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d0cf70fa72233889706fb6a8b16f5162e789630a8aff06d2c05bc5e6eee21d46`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
