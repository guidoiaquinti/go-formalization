# Independent review of `encoding/json.UnsupportedTypeError.Error`

**Verdict: FAITHFUL**

Evidence SHA-256: `a9af030ef08b414e2db6c6d21079e8f4caf7ddb6c0f57e297d419b8debe4a6ab`

Type.String supplies the type name. A missing type panics before a message can be composed.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 61,009 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected eleven altered outcomes.

Previous fingerprint `d367fbaf5f28a8009fc444ce244612c6d72d5a6d2ae7a780432e1270694890f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3baa3b8d4d7f52d17a28a3fe3923ed4005504de8bf8045458b7508af15002d3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bdad2b9180716ed6926974e931da79ed66dc4360d0d7f540a0acb65fce6869d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12d44331ba750ceee31f9a9bace882f767a9a992b9b026ad08af8b1c3cc3b52b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `559b5b39108b5605d22909774437e62ff28d241ee49abd59ef5c897de6efd214`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a430fd4d171a09281d1438795c7aef69df4eed04621dbaebda4e0620160e1a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a885a155edddc11b272ccf3fa01dd42cd75c97ffe643934434f8a94ff8c90e17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8848bfe356398e6a38e881768c11e15a9e8d305e10149bd1cabdb3c87fcfba4a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5241e733a5ac7c4ad8d129d0ecde8a3908ac7d417f92161fc63b3e7d8fca5432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6144c170bee19b5a5bf84b34dafd611a6b322a94a65f59fe90937bea34a12592`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68e57a1819e0d504465cb6d5fab9da8a5a394ee47c4aae76b31a7b6c99a627e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe581651c47f274c424c152737c5b983454508ecb53426ef85324881ec393c3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3fee185a8376f6e8ac062f1e711fe106f53d5d2157b465cd26a1a412d59ac6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1e9239d0d4aa10313f3769fa55882b3a596a2fec0ab9234dec45fb0755ccfb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afeb1188ddee506b2c35577ffe20922696108d6f380b2c52d1b07cebb63f09db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34d152efbca0b3395d264bf84481edcae07cd931507b868cccfbb671ed9114e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7042a8581c6c1fe83824daadceeaf9bc9323d8f018be62c42fc6a901200db02c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7602c9d937799bcad7618882b59a381b7efcc2417cf27f892c7551218b69967`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3dbcb65813f5746c63a5f551ff0d5c6d1605b083aae278be691f6ee2c63c870`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7f739ce99393a5db70b24e5c3e3e952f6e770337501236db020ba6bd34cbeda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0002b1e1430dfb834f54128b4c9939e7b5175ef583997066c004b32dd41be525`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `171ae5c4c15f49e8100598e5a55b62bd7af780617a4ca8081228db70a969f22c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05ea4cc82687f146d3f2ff482b03b7f0e8aef09c35bbdf8c832523cafe2a4e5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16b32bd10debbf7edef5778940761aa98d5ffdaaf1aa533e2870b7187b24a09e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8fb88e74e1ade3cbbf4e63871f335a73e3173d3eb1bc1db684167d2c9e10ae5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `939fe988c160b6bad1eb8151c327baf42ff0f9e7e6ae9bbf0c3b26a738d53105`.

I reviewed evidence commit `9c215c3` against the default Go 1.27.0 compatibility sources in `src/encoding/json/v2_scanner.go`, `v2_encode.go` and `v2_decode.go`. The method prefixes the reflected type name and panics when the type or receiver is nil. Lean treats the reflected type name as a supplied value.

Pinned Go and Lean agreed on 1,009 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/encoding/json/compat-errors`. Six independent literal fixtures passed with `go run ./difftest/encoding/json/compat-errors/review` and detected eleven incorrect outcomes across the group. The scoped kernel audit passed. Scope covers direct error methods and their default compatibility implementation. Reflection formatting internals and callback bodies are supplied inputs. [Independent control](../../../../difftest/encoding/json/compat-errors/review/main.go)
