# Independent review of `index/suffixarray.ints.get`

**Verdict: FAITHFUL**

## Independent proof revalidation

The proof checks signed reads, both representation branches, nil receiver, and bounds errors. Choosing the int32 view by positive length instead of nilness failed the new read and bounds theorems.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Pinned native direct Go via a same-package overlay. Independent signed arithmetic and view geometry oracle. Includes pointer aliasing where capacity is positive, both storage widths, alternate backing states, signed extrema and spare capacity. 56,448 boundaries and 60,000 samples at seeds 17, 2718 and 65537.

Legal slice backing geometry and feasible lengths, including explicit nil and nonnil empty storage. Observes nil-receiver and bounds panic classes. Concurrency, corruption of slice headers and intentional mutation of the public Bytes result are outside scope.

## Prior review history

Previous verdict was FAITHFUL.

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Accessors.lean) · [Comparison](../../../../difftest/index/suffixarray/accessors/check.go)

Evidence SHA-256: `d0ccc54496b6b482ad276b62d8b21cd03b853d0560eff572ceaaada2555e472b`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a5a18aa756eac39035a01cef0d77da51794e4bb11dc5e51363c463af6909a16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `968d2f399c5e22607c5f48509c6caf39ed3569ef48b35a584e994a1f3cd409bb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dec21859b6f86095e80c28f5346737de238dab7a7471dc717ea58fa32b804127`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `230eba9065f32099f64d3fa7b020d472a3c7adf90466f827d5080b9cf884a114`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a44b6c293e8e5ccecd0d9bd0e5d5ffe00b9c8b34c2b85047f19485ad7f963c16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76a97a26cbe7ed9598413999fcecbe76cbc331eef12b3df93dc90687554ac4e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9a01034e713b1688e0e853883eba86c51ced6e2ad7cdd93e1a82cc911512bb87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80b8e0dbae94a7480e65dcd1f3ffc66eb35da785026c1489fbf7610cb87b316c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb7ea035a89430376674f6e68a37fd21eb59f6a16ce57b9a3b3f4da484aef944`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbe1f65f4738f44e3e7c1f7badd08f19931b7c3a689490b3f623b2472afc85a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e659fadc5e948776c810bb41c44a0d49588ad5d11024702ff099c59f2e171759`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d358c024463e923a4b744ee28b80cbdbd3f888fa0aa5a4a67bc2e7e057d7e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c0f23a41a2e3b53b36b7b559fb4d613d83e9a151837a6dd66a6396aecfbe19d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa7940210ebe71f49a584d11ac25000eba231af7dfb6ec32cb03a0f24d118c90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `380bdfa4dbacb03967fafa2b2b07523090faf53f1114dcef03e41501814c0016`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c426fb36154e35752ab6fbd3bbf6bb6721bb812fae576a6e8cc0674299fa6d4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `115fd97045a18576443b2ca7fc301b300b28878a2a1ad4e76804042aa2ad1224`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e8da8d0af7ca397c9372568657ef2b80cd507025f27f5de5c638e01ba814bf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `866abaa204f03fe47389a321f018617aa3a03698cb7b570214807c2e23be4564`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cba7c72da8040c0c59482e596658600e08a781e6a7d2321d07d836efd14fe096`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1178716e492a201b8f91035d739a298e6fbe1cd10a47262258abca445b0c8a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d7528305bd4141503a45413f4c98154f6f07ee3ee730c19ca0953faaed0f033`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fc877e1e897cb20c1ae7c4299a83b2ef846a9abc9c2c32bd4adcb045e8261ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fcbe1117b47d12b0d8786a97c7b2817a2af0502a0354afa6d16cdf493ca16601`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a06603b3d4504b9e802401992db76b6940f0812e4c0421812852274bc52675fc`.

I checked evidence commit `f00c370` against the Go 1.27.0 declarations. The int32 branch is selected by nonnilness and sign-extends the stored word. A nonnil empty int32 slice still wins over populated int64 storage and gives a bounds panic. The negative fixture detects zero extension.

I ran `go run ./difftest/index/suffixarray/accessors` and reproduced 56,448 boundary inputs and 20,000 cases each from seeds 17, 2718, and 65537 on pinned native darwin/arm64 and compiled Lean. Six independent literal fixtures passed both with `go run ./difftest/index/suffixarray/accessors/review`. The checks distinguish signed conversion, selected width, exact view capacity and nilness, index and nil-receiver panic classes, and backing contents. The scope assumes legal slice headers and sequential access. [Independent control](../../../../difftest/index/suffixarray/accessors/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method selects int32 storage by nilness and sign-extends the loaded word. Populated int64 storage does not replace an empty nonnil int32 limb, and the control detects zero extension. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 56,448 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8425286f47c514c78a3c7b2a897eeff73a07022c5163957cf5cb9021a53d5a1f`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
