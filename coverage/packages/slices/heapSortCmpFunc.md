# Independent review of `slices.heapSortCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/LocalSorts.lean) · [Comparison](../../../difftest/slices/local-sorts/check.go)

Evidence SHA-256: `a56fbc57035e5cb4b7fa4a7534b06ec6f09d8b7148821215bbd4aa96c748451d`

## Independent review, 2026-11-28

The pinned path performs the drain swap before the next sift. The controlled fault proves that this write remains visible and distinguishes comparison before the exchange. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `35e9e22d0e807f6e84634223b110521661e65242b1dc972a038b2ff60a90e0f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a6e20ce047438e245ed04ebd177857d77a79cad9c3cd85d25337344fddc445a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d7a79b83f9c1f59472e3b15879d57e282864cb0287a14f14986b87d70f4c747`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f683e80af1016ac43a55c77d963170fc69d67bc6f3aedd0f2fe0ff760afd31de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d498bfd0fa17a5f8b601cf286c21692713f68d1ef99e789bc09ed7cd17714d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5b1442f4fea3751f8bf55ac1824cb7f35090fff610a2732359aaa6488121ab8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a1867721040c8b6ceb6a07a56c2df6286fb0f253b56cbfee85c4e6f299eca00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00c0cdc85dc311ff4b715fa5166dbda24adb327ed8acd94623c6484e6bf12253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9c9101b25cd1bd0dee86b42ea350a1b08777af20d316db4f1193780da71258c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `256a932adc5ab041e96bf214af80eeb86806fd7418a7015653177ed0ddb7cb44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d80cdec29df54b9b96f3164f7dd951c9319036b999cb3cc7b6e1c0115b669a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f18a76f01949a062a865c02cdbfd109e6de9ca2f331e43b8f55879e915d914fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7936aabf36fc908b3a15b9b9d258cb0af8690826867a17be1080eddf7b119961`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ff61d0e30f494d5078827577bef6cfb1ad1cab22fe835ad1ddbd197f7c2a4e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `315fea89c68bf9eb332f6965e30c459d4b2dfea237001a44b997d696d6700a63`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8b3420dba40f6f70c1b9796818e1cbe6e3805a117d0a1d6c296f150a2e6b48d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `879e7e04d3574a47e27ad269007e9030502cc0827414c4dcf8e9770405331c88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f2a43d4d490e4be100576698b3d1cb164d3d8023975d57190ec32d0377f9fe1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f6986459245b5752000847d47fc07aa6fc834a511ef670531b990307bf7a5fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `809942ba08f8ac68e779a501103a9635f12ed81582f63c67173236d247b94216`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07895e7d05a2b3000492b0e885f7ad51d346211b2ccfc4e770349b6012a9223e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `25c6a7677c87b4b20038c878485985e8c4d5193192744b2be481df6243265a19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd80e1ef3af3f5e99c03389d749a557e8dd5c49e9b42393784bf14ae9f69337d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80035bd1e44aafeb3448b166564be4353a0ce0906022ea16988f3532b27a29e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e14ca6ccddd2fdc35cc71e20a9a7f74821383e76381dbc1ca2e18abbb10c06f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad5e92e5c07325bdf737fb9b1f1e5b7db97f7e37798b5d74d052d6cc97a1fee9`.

I checked evidence commit `d508653` against the private Go 1.27.0 helpers and their Lean counterparts. Heap sort builds from the last parent toward zero, then exchanges the root with each descending endpoint before sifting the shortened heap. The independent panic after the first drain exchange preserves [91,3,1,4,92], exposing a missing or delayed exchange. Empty ranges make no comparator call. The source and model keep changes inside the given subrange. The model carries the typed panic and trace while suppressing all later comparisons and writes.

My `go run ./difftest/slices/local-sorts` replay passed 12,963 boundary rows across the three pairs and 20,000 sampled rows per pair for each seed 17, 2718 and 65537 against the pinned private Go overlay and compiled Lean. The independent `go run ./difftest/slices/local-sorts/review` passed six literal fixtures, two per pair, and checked insertion rollback, sift comparison order and heap drain exchange mutations. [Independent control](../../../difftest/slices/local-sorts/review/main.go)

The native observations cover valid int64 subranges and representable heap indices, plus comparator scripts that may return inconsistent results or panic. Callback mutation, invalid bounds, signed index overflow, concurrent access, and other generic instantiations are outside this replay.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
