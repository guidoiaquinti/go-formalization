# Independent review of `compress/flate.dictDecoder.readFlush`

**Verdict: FAITHFUL**

The view starts at the old reader and ends at the old writer with spare backing capacity preserved. The source moves the reader to the writer and resets both cursors with full set at the end of the visible window. The theorem establishes the wrap state. Independent native controls check both alias directions as well as the payload and wrap.

The scoped Lean axiom audit passed and the pinned Go 1.27.0 and Lean comparison replayed 991 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The author scope covers nonnil decoder state with ordered cursors, legal buffer geometry, and in-range mark counts. The model represents slice origin and geometry, with backing identity checked in native Go. Panic text and concurrent mutation are outside scope.

Seven literal controls check both pinned native Go and Lean, including nil versus nonnil empty views. Clipping write capacity to the visible suffix disagrees on 3 rows. Wrapping the flush at capacity or allowing a write into spare capacity each disagrees on 2. A separate same-package overlay checks bidirectional aliasing and failed-write atomicity on one stateful trace.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/dictionary-state/review
```

Evidence SHA-256: `a7fdc941293f46847f993403dd4864f937450ff285998fe5f3719e59c5a5073c`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3a3f3c800937b0614d7c40ab01a3ae305476a4043c01a18827bfb3f7cfa34e1c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3a2e0172086af08512f6551a7173a88276e3d70df6d76cfb182cc63e1a59f622`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ee1a12b4ffcb55d9920402f44337a497339bc93e8c6abf7a33c4f042ad4ff9f3`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0856e66ee1c38d92517967e8b500257992262cbf195f64037602c267d58807a6`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4ad46e51781266583994d81ad3db20ad336b56a4eabc222b50e11696e1352f5f`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `98f981deca7f0fb8347161b8a1f2d18218ff54ffb0c91066f996769856361892`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3625d08035b37a4a40649fea3e9d5c7d296bacb227b7a340a4edce616806035b`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `017ac794e75a9408f1a6ff7564fbf2611c39e32720c00c9718d35fc60934e3af`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `1cf2b2005d8f6892547087c4ff309faa8c311b4887c0b97e1457ceb37a11f8a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1eb377a088c82dc3c9ff5709b2586b753b744a875aa3d967d840146fb6ec04ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fbb23cae303a95c9f00d8160f5f5f020f1e9b8029ca2e3aa1f8183c2dd519f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f89116aa0715c93933c6cbb10bd5ec0da45df81dc21413763b471c47bbe3180`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fca97038970f4d58c4dc00767e23418717c4b9eb5a7204aac7af6b6dd72a5003`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2a2a22ea77daceb8bba3e9ddfdb0ef1f8134a2a30b4e89eed0d7729ca8e57c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e46aae141aa459c0e8bf7ebfc3e85ee38f35329d17b341b8e6d8d44e96d1838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dd07c90cb359886bce1ba5fb8c41ea637283dd2e9042464b6e22314fb543f9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dd92332f03b27f2680ad78b33737d18567eb108b249d9d1fae0649fc4304878`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ba1ec48b787e305c8bae7fbe79d71751bd36daf5d053a40d13ce930b5847fda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b74743f7a9ef17e4ecb4b7d50bc3c2636e61eddaab1b148b72072f1e7838d32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cdbfa61608eac72e4a73e5b859709c12a6790d124721b3c7ce824ab106ba21be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60c20d2882f2c23e44695fc3e543528ee3640ddc7b3db44519965e707e2200de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f875e39deb9b2daab03d6352f0fc01afc0c870a508d2c7f7c69e8dc593a3d5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e9cb64bbcf085a9d357a1a37a3827554946c35d5bec4e9dd809fdc1d805962a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa5a0d4d0ee5ab1055c1b12b016d44feb41338a39f7059735d724b313ce2ff91`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eec7a3fa8f0fc64ec2fdda881e974921da6b16d306db3f9545f1021f1421544f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a51976367c140b58e76f06276d175ea1cfecbaaa3c784c58e44960b550df100b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eade4d2c061b894d0876d71ae34a1038d97ca6531eddc87c00318986c12e9d9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70025fbcf01d79591080239e9025c0f694e04ddc1162d58ad070787e39b513b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80a8e084ce9ebea98fd134bdb30363807cc107aa49eb3d2df20ad8bcf6c4528a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `862e3bc53601840c3324c66e1b36795e39a99f35c324dac6cc283f7f967df29f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08f5cd5360db88961c6e0118d18a0fe9adaa13c16dea8597f482b399c7c86a70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce05772996b60fc74e9eb7735f30d5015bd46ca5b2fdfc0af25c81747d07d8d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad6e2d37d4eee03ff6b18fa561ed8efb5df86580d7e11e53a2968fd2a0ecb3b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `58916ed859834e1f72a6056dea6237dbed3f178c6d88f76ca3c5b18d782d76cd`.
