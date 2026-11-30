# Independent review of `compress/flate.dictDecoder.histSize`

**Verdict: FAITHFUL**

The full flag switches from the write cursor to the visible window length. The theorem checks the full branch. A control holds the flag true while the cursor remains inside the window.

The scoped Lean axiom audit passed and the pinned Go 1.27.0 and Lean comparison replayed 991 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The author scope covers nonnil decoder state with ordered cursors, legal buffer geometry, and in-range mark counts. The model represents slice origin and geometry, with backing identity checked in native Go. Panic text and concurrent mutation are outside scope.

Seven literal controls check both pinned native Go and Lean, including nil versus nonnil empty views. Clipping write capacity to the visible suffix disagrees on 3 rows. Wrapping the flush at capacity or allowing a write into spare capacity each disagrees on 2. A separate same-package overlay checks bidirectional aliasing and failed-write atomicity on one stateful trace.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/dictionary-state/review
```

Evidence SHA-256: `3610121555f497a51e807e7f4a70fed8bb0580e4af472a12e7e2d7cc9ac2c78c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0b26c84ae2f4fe4408e52b13ddcfe4bdd754bbd230c5114f0a9eb117da7ebb31`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `56803f3d01428f0d55e122a020336531071f85a3c154bb953477443356aa42e7`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `50cc92b9a206176b7d1002cbdaa9898831a9839dbd74cd7a085d4321e21c6ff1`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `1c8d2984039342c0a4303a2699d2be6009ed0c44c8cad6a2e6c9cc337b10f07c`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `301fba3a1c1854c5c6fb742841751ea94f517161e350fa6c5fe875fd842b8f47`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ce5152c705cf653d373231370d8e8578fd3ece05dbcbc690fbf255d2520ab2f1`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `bda7777f169d16c5450ad170940dbf30d9fc07617ab57cff34a245af784f90d3`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `12aa393901f2c714202637ae49a654a535ecf62f7ca8ca1193434b8f228f9783`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `4c5adcd3cc8d9255232c43033ddc791379b6d629c021d541d2b11de1df7e2b17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c942aa223d448c9b057478485a8a7a5053c2290790d2243ccebba14c9b249e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f144a773f2e1121730e62cd9d20ad523b24cbad6c4481a197fd5e9f59804807`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `91601eccb01fc985266d4605b72bb1134b1ccfdb492a937dd6a277d0c93a465a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fac9ed577449703799e49451979035b9c595e66eb51f96b33da813f95f4f5a81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f2cc9ca829b59ff1d281fb3c2162a150aa11e0b9ef132e3d63d31de5fbb1b4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05bf0d7121cc3e8e7686a5385adaa959a691ce5c5a546fcf0b07abddae905b1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20b39c91446ca141bd8f7b73da4daefca5ded7019aef7bf161e0208b6f0d778e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `687c5b41786b8dcd80b369a303044cadbc643776a86c146c940aba6fb2839beb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72959826346c690646c93c454a7ed7481f04eddbe47e374b8547531f3499ae83`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `02c00fd8db7d7ab1beea41c5bb83ff5b735db687a8980033e368ade150a7c03f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbf3357d41d631514079176c58a4236b2f08d4a5f9bb3ecd9f84841972239133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4163eb9252ccf75ec44b5178fadb4116ecbf7617f9e14c6d2fb00bc984436d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b6234b603905a6c0bb55c82c9c9c63d5ff4d7eddcd4659811af795f801b3723`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63898faf767aa87d8aab20f5fa3d517fb41b34d8c946f0776c9e9662f4b398c8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1601f45bdbacfb562b7a784fdd426a6c50bae421ef9b9aa8db7c404388bfa47d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3dab62545c0361697de6b18805ea406b38f5669b429e0b0fab0dad295157c018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9333bedb25d355f2ab403b18444b7345059d76d388f435b8eb8433ab35fd3197`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `917e2e79361c4cc4e00c07d534150e457af4356eb4258fbefe2852dc8ff66e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9625e2bfb159ddad44c255656b706532eaf39d03b1c70507707b1d8f33a9e53c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1bc75938d0221fab7b4eba3fddd624127c684a3fa36e5c055f9fce20914a5fbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a13c327ca9752a98abb83d959d5e7b7eb5f0ff950c0ec3ad9ecb2e5b87be6b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `187e6409cb904d78c6b843d64996707952b7bc0dcfdeee4352629f52987d593a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27a7d4b85e179fcbd1a602e17d6ca79bab889851ffff5617a127ca70a2fab891`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c25ac8c3da52d6acb8b0ab39106e8ebab4a1a8478d80d8a00dc0fcc5face7c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3ce7e6c218260d55a3969f7091e970ce615a73f72eaa5c64747d2a4122f96db`.
