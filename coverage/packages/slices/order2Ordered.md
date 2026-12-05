# Independent review of `slices.order2Ordered`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/Order2.lean) · [Comparison](../../../difftest/slices/order2/check.go)

Evidence SHA-256: `22034e71c81bc164300c4e2a46b5b0a5e190045bd7efc6363275b1f53027d195`

## Independent review, 2026-11-28

A strict inversion switches the returned indices and increments the swap counter without editing the input. Direct pinned comparisons exercise integer and float ordering including NaNs and signed zeros. The control rejects reordering a tie and using raw float comparison for NaNs. There are 20,736 boundaries and 60,000 samples. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `e303b911d24312df6eba6a493329dcb415f7cfb0ab6a4134d74c1485a305585f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5da253d2be1a711bbe88f534d47c2e128030ee206cb24e133d7cfdde4874c0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89d7fadc550ce382c23bf8330bd91960fcda5b983d5fb94461ab752e7b42f84e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76c9ccca740302e589b8dac1c8933269b67c9ffc21a45c5845ca1c5668aaa540`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `278144f07b8c9c5a338f4bccdd6f1a7187365bb8cbcd16343daf5536654a9bf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be7c7f56b1443bfe5bbaa47f491226efcbe68f750afe0e7a3878c5fe1c182977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5c559a2db1790ded5121e68a6f13f5aad902dd9c16515b53e66ad08724cee24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c0ba226dcc5da284a1ad21f821615c138fa3230cf4911a5af56683ca1dd0f2d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88708e2e2efa3a1449311d41e6b728c21be5e14bfb39f52d5cbf3f33205fe607`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c71a2526a55c47aced27f731e10abb8fad160f1632a9ed1f2458bfe8cfd6567`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5c384aab1c35896e9847ba31c75b09da063a0f073e7bd1ef293c62ccf5487d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `569b95d75473a55ee6b45742d0aaf0050311c853216cada66a6a766a3ead192a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1fa10c4cc3feca87a5b972f19ac4e85d591674dd1fad49fe0655fdc37c3d3f6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7414fd09818d124fe3afab535bac0ec090e9444419fc85374a728de3bd46aae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1a2751bc85befd6056e49a17d72c77e80b79a5771ddd260a8caff87968c3a1f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd4364a6f0cd60c7d1c7914084f639dd10851eb4da985bba76345e55f57cea06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eab734f0f4f98ea03875e303db7c9a988d68d54c4b622b039503bd7b31032fb8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b8568016c810768b745dd9464335e9c3f9615199ce94a58d1c4b2b7e496d36c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fc11294b38987cfaef9fde5589a2c4bf85e28e14ee94132f04fd468fab713e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d9765440c49ce94ec71face5a71ffda8f3f925a08e26b0b932e6a6ea5278722`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `537e406a95e3dd461307cc09dc122bc67e16b12167a49f508d91bfb301643a0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec1101bfb7575da2981c2f8995f7c656980b366f177319b521307bbc28c3421d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `186010b526636ceac47d459930c78b89b16689de271416d4164ec8ba2192dc6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7001b454668b3d8ed527ac3af34b651af277add5d2f10e69bc8302ea05a21a1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `51da4fb77c75b9fa2eeae20939b1aeec604ea05976de432d152099ba5b60b4af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dff1ef2676931dd0d5b3534f0b9fdb9b12722c7cdacf1a1c67c6c280fc06c610`.

I checked evidence commit `73b738f` against Go 1.27.0. The two implementations access the supplied values in the strict comparison with `data[b]` first and `data[a]` second. The data stays intact. On inversion the Go helper increments the counter and returns the reversed indices. The Lean model wraps the increment at the native word width and faults on a nil counter only in that branch. The comparator variant calls once, before accessing the counter, and preserves the callback's panic payload. The reviewed model treats the ordered comparison as a supplied relation and the floating executable instantiation matches `cmp.Less`, including NaN ordering and equality of signed zeros.

I ran `go run ./difftest/slices/order2` with pinned Go and compiled Lean, reproducing 20,736 boundaries and 20,000 per seed 17, 2718, and 65537 on darwin/arm64. Seven independent literal fixtures also passed both engines with `go run ./difftest/slices/order2/review`. The fixtures reject reversing the comparator argument order, treating ties as inversions, accessing a nil counter before a typed callback panic, and applying ordinary floating-point less-than to a NaN. A negative comparison from native MaxInt wraps the counter to MinInt while returning the swapped pair. [Independent control](../../../difftest/slices/order2/review/main.go)

The comparison covers legal indices, the native-width counter, and prescribed comparator results or typed panics. Comparator mutation of the input or counter, invalid indices, concurrency, and additional native instantiations are outside the registered domain.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
