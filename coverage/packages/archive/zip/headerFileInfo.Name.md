# Independent review of `archive/zip.headerFileInfo.Name`

**Verdict: FAITHFUL**

Evidence SHA-256: `62119c3425c47a3e9746739c4326d1a33228981666c79b30ab43df0adeab6883`

The accessor projects path.Base of the live header name. The fixed native controls cover trailing slash and raw bytes.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,521 rows using seeds 17, 2718 and 65537. Six fixed controls passed and rejected nine altered observations.

Previous fingerprint `0867a87edc7897c06dd3788319a2e4fabb9316261b7b1c294b2bd79be1c89647`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb0262368ea3afc75bbfacb21539e9279baf2024f5e89c9a90bd2d35eda5a4c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a77444c2cc1c6fd96bb6b5fdc461904bd17cd3c730012e85996a9b23a87e754c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a5f347767f4d09516742293d088e0940d3c3e124b606aa584b5e7a0aa196eb1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `164701c550a7c76bc9ed440f73a028e65310c40d284b2107ff545c928d13363b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d145eee27acf15c8fe8db0eb349597b5aad869485de1b8a9af3170a770d0b799`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `349a63dba1326714582e73c49de6ec38d1f916bd948013bed1a317581ba9cc36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6fd1d40009798e6565c49da74cd4e481a47ed573fbefc5c613470d1a62a4bf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01781eec822c4aec13ae757aa8512c3199120fbd9c36f3f2bd5771d2d33fdcd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e8a709d9fdea481365ad0a511a648eb832618011b7fcb964699ad82f75477fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5158a684c9946879effe705d476d332494c8ba3d755e85c931c35d9ce60d1e32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e31d116b138a7ee3c883c4e44a2fd35ece092da14b099363f60ba9c5780916a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `024828cee7e4a2cb54e13ca7b8a7d50a3880cfaca705e54a795d41a66b39462e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fb577def3a08fcce8590a24acdd27828bf8139bb8ce225390be97d18727d996f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63d48201c483674ff43045a166e5e6e0049e609e227e34f35a7eec618cd31140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34f704d7c7443f0295871c30f9cb7c22778e9f97d242fee6d1e59871292a7711`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `687df6cdd3eec6b3faa579c42333c46a47b21593688c600304964b970c459368`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09d3c404b7b2646eb03f364c44a34e4c8b5d760cbea4de46894cd4a211091ee4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b2132f21f7efab680f17091f8e275f7177040f373a2c4c3bb0d51cbcbe9dbbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca95aacc255a8e6a54bf8801541a974e774a8c6611731379faeee5bebbe98291`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d28db6f0fdd48da76128c5365aaa581a14246f43a9c7696f7aa99542a5e79b25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76437fc927fbba38534210d12b98485072c503422b770cba7e5b68067161b519`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5333adde5fedd039165a89bfabd01ff36b42a740e3bf0f51449512eac5af404b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `199d936efe855c108081520fd9701027a0d1722406197d5bb537c717d774b0f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7735bce1753a7e2bac385c3d1234249813f70ab9379d1adf65ffcc2cc3655f96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dec321881440d0c4ca935b7b5c85af2a72c26d3aa3ab0c842c892d05d30273e8`.

I reviewed evidence commit `f8984ef` against Go 1.27.0 `src/archive/zip/struct.go`. Pinned Go delegates to path.Base. The model trims trailing slashes and retains the last slash-delimited raw byte component. The fixtures distinguish malformed bytes, a literal backslash, empty input and all slashes.

The pinned native and Lean comparison at `go run ./difftest/archive/zip/header-info` passed 2,520 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Six independent rows passed with `go run ./difftest/archive/zip/header-info/review` and rejected nine incorrect outcomes across the group. Native checks update header fields after view creation. The Lean identity model abstracts native object layout. Nil header inputs cover FileInfo, Sys and Info. Field accessors are scoped to nonnil headers. [Independent control](../../../../difftest/archive/zip/header-info/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
