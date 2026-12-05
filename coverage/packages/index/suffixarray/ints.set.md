# Independent review of `index/suffixarray.ints.set`

**Verdict: FAITHFUL**

## Independent proof revalidation

The proof checks exact signed-width storage conversion and preservation of other cells, the inactive view, and view geometry. The independent Go control rejects a full-width store in the int32 path.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Pinned native direct Go via a same-package overlay. Independent signed arithmetic and view geometry oracle. Includes pointer aliasing where capacity is positive, both storage widths, alternate backing states, signed extrema and spare capacity. 56,448 boundaries and 60,000 samples at seeds 17, 2718 and 65537.

Legal slice backing geometry and feasible lengths, including explicit nil and nonnil empty storage. Observes nil-receiver and bounds panic classes. Concurrency, corruption of slice headers and intentional mutation of the public Bytes result are outside scope.

## Prior review history

Previous verdict was FAITHFUL.

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Accessors.lean) · [Comparison](../../../../difftest/index/suffixarray/accessors/check.go)

Evidence SHA-256: `174afa114a35900c7d2e7b7710eb03f99c9d95988f34c60e5ef680ced873681e`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f93178cbdb9b10c06ba1311ea5c08177bcc131784df1127fbdb3b36a8fe2234`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `804a2a0a234a78c43810482111c25ab78018c578f61a7c54f9655e7630e32f4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebdcd0a8e7de0b44850b9b2aa5cb5ac9a15432f6448abc01a24ef9ceb25813e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afe50835a6ebfb0bfece99f3212e0d0ad8640a9a1472df6b66572f9b4b310425`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7ae709e9cc72979a758d5a5d903aa1925a30f473126a763b49614e063264b8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbeb7cb0f85032782cfdff0a56a40a3a408a7b95ccaf02ce54532aa666d582c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75b9aa2e7bc7eff07be6c92d0eb816c91099cba1e64038ceff19686db2546095`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c87faf7e85e5b19670873ba1aaa37d35b6bfe9f86820e1c981fb47c050068d8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `499dd27d405672ca6ae53875df958b56a7834dcc2a545d4c3bac7af39b062fe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6850cf2c4c9175c106abd0bcd04cb2efa7432327777f5a9dea0958d6bdec1156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fac9a535845f8b1e5a2894038457fb99e999484fd74393a944d2eb7fcf9e909`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `118e61e331a78458bb54a3b222a5e50cd04995b4fe415a0564400a31c65babe0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b22c56f0a4dcf0bf598ba1e466b00cc4de2d66eed12adc1d0150f27e106ae76a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d75d6a2bb4de1e105ca05eb475782ec4bebddd7b7cf43b1fcca370b2695b318`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adaaa43986ad919296cac0e2563dec8b0b6ba4140e563aba714e9905978bad27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31a57807cb0c6384312049fd4b085dfb6d0e37c8464a93f3b71ec0daac1029d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf707b3d1396c0b001a50685106540314a5a5f199508525b846df925046fcec7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d82318c729c20d9da3487d712f0d148f3f72dea5070d4a45aa6c9262da9ce4fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `941d8629edfb2474a05fb724457cbb64bc74de6335313ef26a5b208bff2dfeb7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcbd5bf4dfdf933ca62ed00813bc998e3b01d37ada9da17f89ceed72a9cfa4af`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a068db02253bebd030cc69a141dde1451436e8e1e3540859555cdb03f7ba457b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5df178075ff9a4129b02562b48ec680286e4e3d615754f2a1a858188357ba7e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae468745c236bf7ee7ebc40e7caa86c592123f3c809913d3473f10a50a0f77f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d4505b1a78e6333cc18a7a229a86a377769396720d485afdf5c535319d535000`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2eeeb32016f5b0f7ffe496fb694723daf958783d6e80f12ad510ea6693f147ff`.

I checked evidence commit `f00c370` against the Go 1.27.0 declarations. The selected backing cell changes after bounds validation. The positive 4294967294 input becomes negative two in int32 storage and detects retaining the full source width. A failed index leaves backing intact.

I ran `go run ./difftest/index/suffixarray/accessors` and reproduced 56,448 boundary inputs and 20,000 cases each from seeds 17, 2718, and 65537 on pinned native darwin/arm64 and compiled Lean. Six independent literal fixtures passed both with `go run ./difftest/index/suffixarray/accessors/review`. The checks distinguish signed conversion, selected width, exact view capacity and nilness, index and nil-receiver panic classes, and backing contents. The scope assumes legal slice headers and sequential access. [Independent control](../../../../difftest/index/suffixarray/accessors/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method writes the selected backing cell and narrows int32 values modulo 2^32. The control detects a full-width store, and the differential observes backing state after success and bounds failure. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 56,448 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ee38e1de790b44d502798b52034d43bc425bc3aa989ef782440d8102fac5c663`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
