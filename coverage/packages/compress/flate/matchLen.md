# Independent review of `compress/flate.matchLen`

**Verdict: FAITHFUL**

The pinned Go 1.27.0 implementation checks each eight-byte load against the right slice's capacity. A mismatch in a successfully loaded word returns before the tail transition, even when the differing offset is beyond the original visible length. The little-endian XOR places earlier differing bytes in lower bits, so the trailing-zero count divided by eight gives the first differing byte in that word.

When all preceding words match, `b[n:]` requires the consumed prefix to fit the original visible view, including when the left tail is empty. The subsequent `b[:len(a)]` can extend that tail through the remaining capacity and must succeed before any tail mismatch is observed. Lean models both checks and the earlier word-load checks. The claim covers legal slice geometry and distinguishes a slice bounds failure from a successful result.

The pinned native Go and Lean replay passed 6,084 fixed and 60,000 sampled cases on darwin/arm64 using seeds 17, 2718 and 65537. The three registered theorems cover empty left input, reslicing an initially empty visible view into a matching two-byte tail, and failure after an equal word when its eight-byte extent exceeds the visible length. The scoped Lean axiom audit found only `propext`, `Classical.choice` and `Quot.sound`.

The reviewer control uses 13 literal outcomes on both compiled Lean and the pinned Go overlay. It distinguishes capacity from visible length, and exercises the last byte of each of two blocks, matching words followed by a zero-length tail, and a partial tail with insufficient capacity despite an available first mismatch. Limiting reads to visible length fails 6 controls. Omitting the visible-length check at tail transition fails 2. Checking bounds only as each byte is read fails 3.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/match-length/review
```

Evidence SHA-256: `70bedd0f2cc0eb269d3b1275cc4a90432f99ce5a0f4dabafd5f423d6055f48bf`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `da122f89e757b38adbd76f35f1808fd840ffb90879f87471e33521987d7b8b26`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `57927fc3bb09a9f7af8fcf727ed67589b63c64af1f1d227947ebf2c109eef0b5`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `768a399a4f2c8fcf54e076da053891e5efe1e1a1b3f6d76ba3836b12d481c40c`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d1c45ad72cc22a60516069600223bdd3a63fbbfef77a7de32634f9774754952f`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `61ea8d022b2ff65c939644e99e0fe081b279763dff85268f7fca03b92a76e6a6`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f8006cc08e1582c627ee926bfa710f26b93640e33df438a462cdf5520682ca59`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `5b88286fa209cc78c05794faebcdaa3c6ee7fef436dc6af123c6761e059ca08d`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3f4f1d8111ccf2980003c7fa3142867799046e901e06c3d49143379c304271f6`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `89baafecf4507a39eced5b23be9b90072cf61d227d61a383c9a028b00277faf8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32466c0163d2b6a4c8e3604e7df9d45e509c58d480d13b1cea2a802052b4e018`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bddf17d3fb379878c84260906354949c00d5904285bd24cdf52d8c61544dca07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb16d51527e5f945cb28bbab4166325ae6585bbd4a0aa4c991b5787bff96db4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3682b0a0764054b2719589000733bcd83320bafb57efbb5d77381daa6425f278`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c9cc2fa90c1d1b5a0759c1f3ef90814963a167374fa8d7e202524b0292ee4b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4cec823d40a93433a4378ea8c928d0cfba4e3a84140fd7d3c5e983faabf2ed7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6d4ba5678ba05b5688d086d51e453b9382a00d38918d8d941fc6bc42c845748`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4bb63f101b3d365b2b747f2364fd7b79b7b97d79a90efcf7d1817fef488a036`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7c7c6d947936054e3d3a6fbee7ca26211371c29c0637e19fecc23f485628ed66`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28bc59c04a465bd954a4287e7d431c00868ddae0eb26c780d8a2726eb51b0a55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `87ebd665b17d718513da2dafe10f95d0811bd84e2e77916f754155b1d23952c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a529d70b1b6b26030ed972dcaea88068b1f5e95c57f4f0110291150d57ca76b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `185cbe62a0c5a6e77a614fb4575884fad46c7814402042ecba75338fd5368043`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `86ea36ba3706525fc9a6f2aa44b10a6a98e991cc56249edfc06f338fa6a8969f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `025d8b45ac6ed78f26cf1befeba29a7524e4de5ef8d98b078175aa407850279d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1fd59ca9cc5354ed1a01081a5aa8f52d2633139fd1c21101f8b703eb976959d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c1999e97264881c2d5c1e8a0bd954408eeda0da2e616becccd67d6edc806a2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0942489107083612559c3277b88d181ae7efeb1e2676cbb9e9170fc47f7cdd3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f259ea2b3d96f915204cc3a55dd657009a5a9ffdec0b161275ef93fac62422ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19679f6270cdb7a14b785d86ec3f9293c1f3c66158c73a8994433bb772a1eff9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `838ac937e1cd044447ef6a4254e9a1ac020f9b60970eb7c0c60d67e66f12f43a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9162686be031d571127da5b3fc6aca308e10ceed2e85d91d4854b2d3b48abaa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37427b4e927a234491c962ecd0ed6a055318b96d38f8c6d134638271b43277b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cef971e76cf219a70dade64fabb43d7b1891cc46be2505fac8c3a6538d75fe9a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40299f6809f95e9faecedd494267fdb56a886f0084bc7dc2421d430339d69aef`.
