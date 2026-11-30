# Independent review of `compress/flate.dictDecoder.writeSlice`

**Verdict: FAITHFUL**

The returned view begins at the writer, including when the visible suffix is empty. The theorem checks the origin. The runnable overlay writes through visible and spare cells and checks that a receiver-backing mutation is visible in the returned view.

The scoped Lean axiom audit passed and the pinned Go 1.27.0 and Lean comparison replayed 991 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. The author scope covers nonnil decoder state with ordered cursors, legal buffer geometry, and in-range mark counts. The model represents slice origin and geometry, with backing identity checked in native Go. Panic text and concurrent mutation are outside scope.

Seven literal controls check both pinned native Go and Lean, including nil versus nonnil empty views. Clipping write capacity to the visible suffix disagrees on 3 rows. Wrapping the flush at capacity or allowing a write into spare capacity each disagrees on 2. A separate same-package overlay checks bidirectional aliasing and failed-write atomicity on one stateful trace.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/compress/flate/dictionary-state/review
```

Evidence SHA-256: `32a40d76191578d9dfdb54ce1b26906c72d25633f79495c20a8e8430720e54e6`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `0af041d1adea96b9dbfcf38b6aea4af2cbf65535b48a434c577b06a94b3cadef`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `394ca98e5764def8b7fe0d5d8155a8df9f7a99cb1ff18f3c680adcf14fbe16b0`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `e5eb5419d6d681ee3174fa96feccdc205bfb7907063b88a707e14c18236e24ec`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f012267ed0671b242cb28dc3dc43005c62f02e10ed4897faf5c18d9f4d9b4dbc`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `96201ee6c5aa507b3fe2ae07ab8785059501705c3c9637b84c09e75861ba3182`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `322d19742162d6ef754b078c8e9da26ea5b2a798b936ad4b993ef91aca46df1d`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `3ca58a946a98da419a582d9f606f84a2bad55b0dfc1e2f7ad6dbf9385e98ffb0`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `471582d37846070b1560ae775fa0ca1e999ade6c92e7b98309de5f198b4fed8f`.

I checked the pinned source, Lean model and registered control against the previously reviewed scoped evidence. The isolated Go 1.27.0 darwin/arm64 comparison and the registered reviewer control passed. Sampled runs used seeds 17, 2718 and 65537, with case counts and distinguishing observations recorded below. Previous digest `0a3e2432af8bdde611fec4ab1f5b4adf00dd62f7a1edd2241e54707202275b69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d80990d3be927a0637cc53e5ff370460c91161e94576aa094546659627719be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `022bcdcab16fd51dcef87ee3616a063ceb698a3f9c6eae67e74a4d8ad7e0f36d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60376374839adb7c16184e8eb958d2c31ac4262e12c68a8d6ab3f8bad2006a26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2ed0537016c9779bcaa07838611d8b8217be2462041a5b598d6522afef62b46`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4c976f07cfffc4d6b0df2291646fef1d696df751e6e17a5fb82851ff898acac9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2fd7097c4a8766d973ba331b220502d60940c0d9e20105089d37af70bcebb8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98d76882fe57dbbe7bb36d7cf4539c7ac7a1b2968d01436603a49267c199b964`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d08cdc5121fe9c3cfc9b0d8c03629c4e9cc2594651d44a9d6ac35417bbd16ec5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2b7cf57bd2b29e2f949359fcec283a0934b3db4a050f9370d09f69ef9135d74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed33bbab1e4183913a330dca05332aca13bad5428e6fefcda2c3d1ecd3a7562c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f275ff7848c9babe4100cdfb4418967ca99d3d5da8299ea983728834f06ff76e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `714b4c96bfd9843644445c0d955f35be30d3f6d281df408ac4ab57f5afc4abb5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee32dae75d752da872132248691c62cf095a3ee1981fa300eb2e9e09b911ea49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e07c7c61b11796e9c23d6e276a72bbd8f55b25f3f1a6320563dafb8742128b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bdf280455534aa0911faa033cfa63d15107a5c3484697569201448253631f3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40d10498141985fb020178bce72f75eb56da9bcf5d797c8e677ad36931e3975d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b6074b1de3606ec86bec5cc2197a8378b2ad7ca1475d124718e47f2ae3de8c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e07a2c2dcebe3fc0cf75000a97598ed5e7acb3ceb97d47031616fb7ddcded78d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd60c1f042ec23cfb3ccbb644d9bf8ea9343cb0941690943bcd75f05088fdfde`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a656af9fefaf115fb99afd11c4cda2578ca35798ada938d79c6759dfa327c1a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cbcd3472d6c47e35ed8abb9b83efd5f8bdd86cf9fda81bbd92bfe3d5fa6e6a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3faa422156bb24fe1e7f574bd9a35049cafa79509ed92047b4a1d988759a04f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1ff600b2c56e2463a9fc10e722cdd6de6038c0ac22d785e22a08c41dd83e728`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `072d5adc71254a1f98ab67a08904aebccb1d97153f96f94220b77e24e454661b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41ce726d23262fce35e56c6f7c98a5fbdeecbe813680506c074aff96264c5e27`.
