# Independent review of `archive/zip.fileListEntry.Mode`

**Verdict: FAITHFUL**

Evidence SHA-256: `2b10460605fccf7c24218477a8fed432bb819e80af033553433661fc279e7ed7`

The method returns the directory bit and read-execute permissions 0555. The control rejects marking it writable.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 62,888 rows using seeds 17, 2718 and 65537. The five fixed reviewer fixtures also passed.

Previous fingerprint `bdadb7072da35bf5dd242f2beabb07f10e26413730989f073322499373108b40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdf2216ed1c75e59aad40c0a062dea8cd374db1d4cb370bb8d171902232984a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b2059f94b1915d9a90b834fe4583513ed99759616cf459bb7ac53adb8400d22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25f397723002651107a0736cbddc8cef3843167d7c7d45359c4ace9271b592ba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b3a1aa701459b6b173cd634bfaf93036596a6a50444436350399df0fcbc8eb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3edb492039ed763019fb2c765bf3ae4e2cce2b3f28ff6dd55451d4cf041e439`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `508663f2592e6268f0a583660df34eef5e30796810246a5731869ef2ed931567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5acfd62f7c32d8c4a6f18328b17c1a402f3853fa96e7056894e4037ee4a6563c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23f455b64cf4e2ce3331a1395e4424543bfe02bb2c6d1e6188d39d6a6e909d2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6065a9a94d6eb735e616250a0c351c217254312f4fcb6c009610b6ead1c05bac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ead513f5fe5b31222ddd29417f5b12acc9f1b7127f1438ab0714a3b8efee4e57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0647a3d6be832e59a10a52245dd3fdfff2a493a872646a896ba5d5a855763606`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17127e364c95cda60528cafe614c381be9a2e7f4114792be072ebea7489d1372`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af72a8cf2cf7036664ac080fc65c44984dbeb47607317aea2f54d2bc81dec491`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b89db4040a092128b8504cf014abf44e863f381e66b06153c92f588952df499d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `65ac63b38ae6f3bac435a3afc628a842e29737fceabdc1694e0b214a858b8bd6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c769d46f11442a09cda849006e59e4403101c547eabcee387720f73cd84b690`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `194d4f578c25760e0cd260c0b116552642d0698664d30c5d65dca7416cf09b5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `348dc1065dd4a3fd8794d99558b0c9a6f0412f4a67b178fbda51a50feca6daa8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `528fd8d5e1df74d83ce239a59a7f34d7c1233c824fab148276fb0a7505cf2410`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d299380dc44310c7dcfe716a962d340587179d01977e2a291100a7a18d02aa29`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2a45ed41500f6db9a04ac022a3ffcce96ad04aada72883db55d34762b2ffb33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7d1f10aaccbae7b35b49d9794802140412427849610d8ec251631dc34d1cf0c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d23d0aa3e6337d0b832c293bf30fa483ee310dee963eee942cb34dd5001000d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab925da5f053ca219f073c88aef8f19ce392744b37638582a6c3a5f315a8908d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1acc8bd8d0b455f5a42a2e38c913151c17d5df16883fecf07921b16d49e234c`.

I checked evidence commit `b3bf2c6` against Go 1.27.0 `src/archive/zip/reader.go`. The method always returns the directory mode with 0555 permission bits. The native fixtures vary both entry flags and attachment.

Pinned same-package Go and Lean agreed on 2,888 fixed inputs and 20,000 sampled inputs per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/archive/zip/file-list-entry`. Five independent rows passed with `go run ./difftest/archive/zip/file-list-entry/review` and rejected fourteen incorrect outcomes across the group. The scoped kernel audit passed. Scope covers byte-level names and nonnil entry metadata. ZIP parsing and monotonic clock state are outside scope. [Independent control](../../../../difftest/archive/zip/file-list-entry/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
