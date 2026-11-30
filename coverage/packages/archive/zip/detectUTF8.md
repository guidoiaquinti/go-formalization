# Independent review of `archive/zip.detectUTF8`

**Verdict: FAITHFUL**

Evidence SHA-256: `943bf8fbc67c5fe2d3b57f28c1b47cb5a6c0c9970e77701911af85daac9e9375`

The rune scan distinguishes a literal RuneError from a malformed one-byte decode. Invalid encoding clears both outputs, including after an earlier rune required the ZIP flag. The controls check the backslash and tilde exceptions.

The current Go 1.27.0 darwin/arm64 and Lean replay passed 125,802 rows using seeds 17, 2718 and 65537. All 65,536 two-byte strings were included and eleven fixed controls rejected nine altered results.

Previous fingerprint `68f1ccf5ce4201865fcbf1ae634dcd955fb97ae16baff24783a9d5da36d0e955`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3671b667d4e1b87a03ad87f2ff49cbef992cc9ce347734e4eda73fcd994ea18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8f6127eaada46d3f4c9cf3ed8855937ebfa21cf7f5e34e8e0cf7a8ad4df10af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d65981d3fac2d7fe7ef6f4a5d5f4cd77b034e5a2c536707de5feba87194bf74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ec538dff6c035115812ca47ff7cf3967b99902507a6d8aa870fd663f5922fc7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fea14edf243472eb9c1ea54a6f2f6188481e1e6a42fe50549d92356f9e4f0c9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `758027d843c23c387ad445a2e7e12df2c606d5805dd1ae5349c708c0ba5905ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfbc3715ce697936d994f13592f90f461f68c8fa456aab7dd71b9a3d7f6bd301`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ff9191be86770d67362ea5ecdbcbcb0d83fcb4f78b635b0c327fd0b36be4a1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f99bdde763f7d43bf4784fe5acd1349d91c99260988fde5183c69772f77594ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6e8bab131651967d4fb4dd13213d7cdef8d8a64afb3afc75d68bb13bf25abfa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52de086ae1ab0500c94a113d59475c36dfcf89c3fdf16c50e0fbc4c5b55f6446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e39750bc0bd5a8e54599e314e13e6b85dfd0b51733cdb8d9806ed6abe5b3d7d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c334c72cecf39987175fa0543e3e317c9a7173437f91121e932232d99db0fc3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8167abce521b9aeb5594af9bb8d0461180382296377833c11b1dab3e852d86a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b178a51221feb0eb7c3f643e907066b5b6ab74491f3cbaa30ff846544d7873d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b2a64a75b2e4bc5259aca8266b4752c14a62f42a282915318069f967bc6df75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6e973c2e33bbf8c49bc56a11c4f46d6d5de371de9cca754e402a9ed445eb7f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28c99f9ef4c02c0bc98366f45a42835838c723b1f10f18289407ef983c7045de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a9e0f2f705335ef6959d8962b80bec303b76097a5623e7b516f4576d3e0a1ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b7b0f378e5b50530cac15855e29c8c7739b2dcf33da4e3d085f9010017533c5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c347f45a5e217d5073fab3d34fea78ed1cd5cfff87c77b9a0f3894a666e7e6d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2b843be6c7e43fee6eec0233d44cdddf9e10b59b6a89720eb016dde1422e0253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31ba50583aedbac88cf416e97c8e4adc3b112992649e3f0df00eba53d71a15a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f80517835ef8abd2e3636f5a795af82ba792857f5b111216c36aa6f1be1eb6ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eed94e964f2ad4f83fcbb680ea38dc14d2b156c1dbe8e76c1b4f28919a8cd1ee`.

Go 1.27.0 accepts valid Unicode and sets the UTF-8 requirement outside the ASCII interval 0x20–0x7d or at backslash. It distinguishes a literal replacement rune from a malformed width-one decode. A malformed suffix clears both flags even after backslash set the requirement. The pinned author replay matched 125,802 inputs, with samples at seeds 17, 2718 and 65537. [Model](../../../lean/GoLean/Archive/Zip/DetectUTF8.lean) · [Comparison](../../../difftest/archive/zip/detect-utf8/check.go)

The independent command `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/archive/zip/detect-utf8/review` passed 11 native and Lean cases and rejected nine changed outcomes. Cases bracket both ASCII cutoffs, cover literal U+FFFD and U+10FFFF, reject surrogate bytes, and exercise malformed bytes after backslash. The scope covers finite raw byte strings and the two detector flags. [Reviewer control](../../../difftest/archive/zip/detect-utf8/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
