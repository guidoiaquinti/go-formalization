# Independent review of `compress/flate.InternalError.Error`

**Verdict: FAITHFUL**

The source appends the original string bytes to the internal-error prefix. The theorem is byte-list concatenation and the literal controls include malformed UTF-8, NUL, a supplementary character and an empty input.

The pinned Go 1.27.0 and Lean comparisons replayed 280 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. The scoped Lean axiom audit passed. The model is scoped to signed offsets, raw strings and the measured nil and nested callback outcomes.

Nine independent controls exercise all four methods with pinned native Go and Lean. Using unsigned decimal formatting disagrees on 4 rows. Replacing malformed UTF-8 disagrees on 3 rows. Formatting the nested error through fmt, which turns its panic into text, disagrees on 1 row.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/error-text/review
```

Evidence SHA-256: `a40743c8f1d232af801d47da0cd996a643bbbf740d61bf98fa94f37ed53fad7a`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3accfec04a61430de74165cc67353ca2118203699c7da497707ac90a9ace1ba1`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3a899ba3a9e0af1527f7ea83c293eff658131d6f070f9b19153635cb9f1ae108`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `6960f4e42ed86bf0a10370aee287e1c143ad2675a1c43c4c4a80fcac10a5e7b0`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3c572daf280f5a76e4985e069e874c9b37e846ad578350c75414dd4255d43c21`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `dd3fc8acdadbac7be790ff4c3660fc429a80280a778b39051f2aabe20d8c386c`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0aa0f69ead0f4e99255c49bcdc7b7d3f513f26e7e89cf6417b9805376513b85d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `da1602b58d10954833aefd6a0d020505b6de6d3e92424ba3713ff3a2a457802a`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `62979a74b83c0c226d6d4e1b1f1dc37e2f6985b6331ca0511a86022702318cd9`.

I independently replayed 280 boundary rows and 60,000 sampled rows on Go 1.27.0 darwin/arm64 and Lean 4.35.0. Sample seeds were 17, 2718 and 65537. The registered reviewer control passed its literal fixtures and mutation checks. The scoped model, differential and reviewer control match the integrated files. Previous digest `2f04be17cb01a2075bcca00eb4767dcfb34caf103f8ddb71e20b3f1ec33841c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be81be746a8a44289819c6805a18ecd11914f792f5925b39d6ba35e7f04e4e69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `029c9885f426f4c7f2397725ad30a882d81f075db76bd78f715730333842fa9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `234237c8a7e2aeba46b0213d2c24987214e83ba3a6ef68617695de6ed886a229`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59365a1b7d9cae66a62bb6d1299439ff9623e4fce0a11b47e1872b579f60d186`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f37bea8eb871f1d8d7e0d45389dba044c183d20518502a3985446455d7dd93c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6bcdc028201c4b8e5cc90faf0434dd133e17d2953e786011bb8dcb3bbc46ddbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1aee04d3392df9fe67410c484ce7655f53bc76c95353a4ec4af65742c91f938c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `072549a11d8e3418994c27472399e09c4cdf8eaf96eb53ceb931135627ca20bd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be8fc1b19c28fd3b7f96671ee31079d0ac6d543069e07e49c25be53c866040ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a91a2a3c6bf992f27c998159bb35c4a5b861e32430b6843970d050e3da66e0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36c4dfe48039dff1c9de428e1f6bcfe1bf40b3814eec0899dfed28eaf3ac0e7e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76e49c790b8d5f459f8e8a91671658ef581812dd5ec7df475e3b6ce91803842c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d190c7cd2e4e032f9f2390eb8245c485218e9ceaab03cf99f46ca40850a5eb3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c452a5bd607bcb58c36e2361a0507ad44b169d2beee98fbb9782db669695dfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `78c68c6c7bd061c5f724c8ab2566e1344b7f71ab24775f96fb20facd8f906e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `979184a00968a1e8247caec8215102d1907475f835e978851948d49129ffe13b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66028709e9bd477a10cdaaad468427c0ecec004a5923c99c537bd018b635fb0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd08afc52a2d03947f99868f0c4c11ed1ab0504ca7560c52300eebf0bb618b14`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `df1d62b070a32b94eed8b9022532b9264c754aec805fdf2c3d1bf46b0170e9d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c8f026224a7028129f3cd32587e0b88a6ae18499a36e69c8b9d262bb07646be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a974f26a785098377c76fada06fa480d069bb0ce4b5de2aef24dcc0d5b045de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `348a4ec3bb078f263ce84e8a9f0d42af2ca54ad87ae173cd0b564204fcb565ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3bbdbf7f20cda2eb26493671c926bd68cf7d8e83018a5bd5224d207d1fe670e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a0ce8a9f625e90a0daa90f1167712e2387d100a37d370c71311b1f06089c292`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0e2a6c7a743ac2c55e8ac05c19f40e3a0ec37ad73d434b87ebc2a911e1babaa`.
