# Independent review of `go/types.NewFunc`

**Verdict: FAITHFUL**

Evidence SHA-256: `6255ab2e5ab43c533b74c1d32394233cb1de5420a90499b31f52f96322d122ef`

The current Go 1.27.0 darwin/arm64 replay passed 60,864 Go and Lean rows across seeds 17, 2718 and 65537. Six fixed controls passed with rejection counts [5, 4, 5, 6, 5, 4, 4, 5, 5, 3, 4]. Inputs distinguish nil interfaces, typed nils and unrelated dynamic types, and check object and signature identities.

Previous fingerprint `75ea0e8a1e4c766b778ff27dee8b63aab573941a3f6dc622a98f291bfbe10272`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b98c2ec22ed3c0daa84788b4f4344718a46967f495c527754cd505a4cc71ca32`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48f571c8c88deda8e30faffe0e905c1a99645a4b0c0af2518023a08bf06180e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e60b07338896b383f6d1e92326fd4387194c4c16e312b36922fddc960cf0fc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc52c9fdc4d29dc4ae8b0c46c67ddb6c4cdccdf4ca7164d1af8262c75da05358`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e90e5e530641634c7c5dab7fcad3a8d785e139725f89f8e866ccd5fa5b62e664`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd40a9aba32cccce5a98b3b3d9f185ece57226c789feab5279ec9d602893d5c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2109115673a93ad64610b9a7f1bb02b5d7eae7eb1c8bf7c14f0cba0a6fde7635`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc4792e12771d6f0cb2c096367e0703114d67cdfc442c3dbe4f6369d86a742da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1daf0e8d1e528ac270f8d9f3d96d87ed9db036ead04b69422e811f61d325e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98a02c4d4130e45a85ffe823ca9e037e0edbc2bb981d9fa7fa7cf9056b9e999a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f4ac0ee84dce968b30f569c535a57aeeee44f2d0ec3d1eefa0ca41dc4081e55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a82978189e3c701e833e0f0bf8e6a4a999ea1c1e402c42d8557449acafeb8715`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c00b2cb241bd6ec93aa9e0f1f00f9ad971c11dd916696374aa64c2d33224dbdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1a4f1561eecdeabf7ca82056f3a9ccad9157d595622c46561013ce477282f1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53da8905c835cf93fbc47e896bfca85bfdda4441fe503e6568026798f600ab8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4c433fd2700f32672850d9aad142e6e14f1a4643eb08cf79f363621b4a1e6a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c872bfd8c567b95b7c4a77251ea0994ff0007c6975339e9961d7adbccd545134`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae715ff0880eb4feb539d7d2c6e227bee4bec375010efd1e0bb71a956ce60a35`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30c2f54e5d2577ed9c623e267f16623b431f3c5b5bdfd30efa8bdfed13dce49e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2773b0e73f5e849a04a5b0ead24f636e5707d62f0e40a7f68f0122cfcf103dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `094e468dfaebd2049c723d75cc1845b131006b474a12089e8a001a726aa4816b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3465717aeedb8dbbc8ca7fc8f0178a1a45b62c7db701d2dd2bab9fa84c33c8e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db719fd3ccd97c3ab0c0821f9ae57f6c3bd26d5372eed08b5c14efadad7be2b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `622e3c1f2e99157782e658bf26195bc49056a3561c44c54388c79c47606e2a38`.

A nil signature produces an absent Type interface and a live signature retains its identity. Native fixtures also check new object identity, zero-valued common fields, empty origin and false function flags.

I checked the pinned Go 1.27.0 source in `src/go/types/object.go` against the model and replayed `go run ./difftest/go/types/object-constructors` on darwin/arm64. The direct comparison passed 864 boundary rows and 60,000 sampled rows with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-constructors/review` checks six fixed Go and Lean cases with literal expected outcomes. The fixed cases reject the output mutant for this declaration in 4 rows. Lean represents reference identity by tokens, and the native overlay checks actual pointers, allocation freshness and constructor defaults. Allocator internals and exact panic diagnostics are outside scope.
