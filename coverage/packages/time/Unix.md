# Independent review of `time.Unix`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/EpochUnits.lean) · [Comparison](../../../difftest/time/epoch-units/check.go)

Evidence SHA-256: `c62cf50d1dd3f4a1759e5573cd3ec4b92021d90aab48048422e8e86faaff0c7b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5198bd5d4a386a1056cad05dca064375b27902abf8e2dcdffb69700a24b924f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `560065657b55e9645346bb6a71cae49909665c3ed52589e4059b246da64d246a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d954955d773c52d685902e978db876a48a3087ed5cb84ab6a8f02ea86072acf1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4037090e4460b66402b6a979bf935a864c800f2109f57c2bf9cd808eec7e04ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b4abcf50d83cc369a90596c7d17b9430087cc22c4f37f0a0dc05f63338dd0a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `74a7646f524833866ddf7186b6369edbd4dfac242bab2ca841cefb8960a9a9f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da9971e3f5e97213f98c1a1a277f167b68d608a346563921c585f34fc9f8c21a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55be01517d4c18f9069391f0b3edf23d3e119286b8ef0ea2bafd9a7a32206ab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22b604cf58c937738009dfa898f423000fbaa6c1e87274210a866cdf79ea77c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1591854c9a54d151c795b99fdbc8d88f2f47f89efee3b3d33cb3cad2e96b31a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24b07b2dd9656cbdfb73a7bfe1e7a5b1ae164aec1d94b67bf504140c0723d4f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b845e08f8c032f9da185f17f8f3fb70cb76f2c19f4ba143e3ce7a79e92bfe46b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `460e04ddb49bacf908a7da749fa7b138d092afa633ebc2018d3ff3aca5b43d96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a1eb8b158564544a4ed91a21710cf9af6e69ed571e6bb54401ab98899d45dac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78f54214d0d26b184a4b838ec47de7e59d53336fd541ad1f19b66bf543373aaf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f65979bdb906a39532bd95571d539fbbf0b8d1f2738da2c3b9553ea6dfb6a47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e6f1c470a1abfb45640538635b38603a0377ae7a8c39f3725071f8ebdc7605c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd223987b4bde3f7dec5369e8dca477b215af920dbbc3dd85889daed67921d0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93a34cbe3a338fd0c0dad4510f1f843a2869ffb00bad6c78c32302d6993bc013`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e9a72283ec371c1aa552b33db98aaecf77c48ab10d2403e645b57a97ce0463a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7916abbcd67b5b36e138228f39678b34586c7c16e2678f45150e37f81b27d13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8a42dbf48f679c06f11e965660035e5b984343e08a87db61dd80824154b48ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fe8226042e6c2efccd1a8c4543a676c73c8511d06e684140c2445758749d59d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1872dc20c064bd938f164bbc965c5d0ed464963655274dec3df75895dab9b213`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e0e5b432d750f9c7f8dfbaa8c98466d5d580a807fea53e6663c2d3e6316abc0`.

I reviewed evidence commit `ff84bc7` against pinned Go 1.27.0 `src/time/time.go`. Pinned Go carries whole nanoseconds into the seconds and borrows for a negative remainder. Lean models the resulting Euclidean remainder and wrapped signed second word. The controls hit both carry and borrow, including overflow of seconds.

Pinned Go and Lean agreed on 2,560 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/time/epoch-units`. Five independent native and Lean rows passed with `go run ./difftest/time/epoch-units/review` and detected eleven wrong outcomes across the group. The scoped kernel audit passed. Raw words outside public representable ranges describe the pinned implementation. Lean tracks time words and native comparison observes the exact Local location pointer. [Independent control](../../../difftest/time/epoch-units/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The public constructor normalizes a signed fraction to a nonnegative nanosecond field and adjusts seconds at native width. Independent fixtures check borrowing and signed extrema. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,560 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `61f767757b0c088f0623798a0b18ab5f1b2d726519aa36f6a05a804d5783df3e`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
