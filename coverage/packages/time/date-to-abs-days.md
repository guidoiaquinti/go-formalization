# Independent review of `time.dateToAbsDays`

**Verdict: FAITHFUL**

Reviewed author commit `7732011` against Go 1.27.0 `src/time/time.go`. The March epoch shifts January and February to the preceding absolute year, uses unsigned intermediate wrap and accepts an unrestricted native day offset. Independent literal dates were derived by Gregorian ordinal counts. Day-zero coercion failed one row.

Pinned Go and Lean matched 15,552 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures passed. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/time/date-components/review` after building `godiff-time-date-components`.

The month helpers use civil months one through twelve, and normalization uses a positive base. Native replay used signed 64-bit machine fields. The direct date helper models the uint64 day word and its modular arithmetic.

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DateComponents.lean) · [Comparison](../../../difftest/time/date-components/check.go)

Evidence SHA-256: `7700c74b7300253dd5f42319f21a53000cd6a99aec8fa98aeb30e37ff7362700`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b4989f86c5ee96f24773ae5dbacaf2132a93569226278fbf45a806067405c1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59f54340ed89f69c2473d3db41b631607a8bc28c5a3be38c02a00acc1dabf7a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d116bb352cc57c8a627217344a9455689ef3ba85274d41a1a977caf41731d2e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c0da40adbcfd2b740ddddba28996f986ccc396cb45a4d1844cea7d8ac401d4ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef9526be66075208e2e2b6eb000890fefd5ba0e93a1ee18eba544c6f4ffcf6ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b978a4590d556f2edb703a7611e346cbe1eaf4e07e4ca7d5d0b339e3d91bf0df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9e9e439e9c674dfb8792f774e0675d07a97e3e8d1ccc8bed9d2c9a56fac74c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `da52e65779beea9b286221f8772bb2c0f7d8321805c110d158b96e625ee9c0ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16b0b57a08137433614cd7b99187eec3b318a50a011671fb95e2e0e232b5586c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81732ae0a2af02e8d6813cf1ab9a886c675342c9c31a630ce7dec29b5492f589`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d0dde14088e61e93d3bc1a45f475d5889c4b9a1c29fc0516b936e61fdc67445`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eef5dffb32fe4e6bd266acd90ff7ad874e164cb61836c037254d3ee743a2d0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a4801653693e71de4a0ee463dc549b27f10ab989f968659f51cfa748af6cc33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98a1215189d3dcb07fab41e71ec041717ef224b0f830e80b75c13f9f4ec4e180`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86ea2ebacc8464ab6d74d2eda1172dd7b527e9c71203a6864b96b198e97ab390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `751077739b13387953f0eac2bbba143d08fffec2f66d9358793ef5b28b3feca4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d00716862d8dea3ddbdefeefc2164bbf08d40a58e394ec7c794cea99954721c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72c8c68d49b3dfb58e7eb88c51f1dd617ff4576de7ec4656ac2f3e0dcf249cd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `772501364671f429b358f52cda497abcb85ff7ed6914b2eb7f4121a321a3f39a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70b50c080a96026a1c2eb6de2943e0a2d369a08bc1cbef11000dcce0c46e615d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ec62d721b92cd7e1b7d6b2d33c96db472023ed062bf39fdb12bd96b84b7e3ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721e5bf2c9cf0f1487f91897308a9e7882e2794eef038a5a98315f9959ab2f2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ae23a514dd54d2e6af6358b7d0e76a6be6feb614abfa539b01a415fec4026b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3eb045426ca1a37cc450a5956c856c6ef1b0ba033e12792ea5b557793cc986dc`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The conversion rotates January and February into the preceding March-based year and follows the native unsigned scaling. Literal March epoch and rollover cases distinguish applying the wrong year shift. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 15,552 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `bdb6f874eccfaca59786cf367429f7dd5e9d0f1460d878ff867798c199843412`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
