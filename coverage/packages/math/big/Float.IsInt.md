# Independent review of `math/big.Float.IsInt`

**Verdict: FAITHFUL**

Reviewed author commit `1c2e687` against pinned Go 1.27.0. The same normalized mantissa changes from fractional to integral at exponent 125. A half stays fractional, and either signed zero is integral. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,236 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject thirteen incorrect observations across the batch. Native review ran on darwin/arm64. The model uses initialized floating-point metadata and normalized finite mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-observers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-observers/review`.
Evidence SHA-256: `a0621b7df5a6fb65693ddfc9b260919bfd3b8fee244c7b4a00d9daca91ee2ab9`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bb7b82342140b480c00ecb8b61e845174a1c38046a6bca6443d89b9065efec45`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `667faa0a8486a6a335508cbe43c3ce41ade1d3662a37bd9029b37e9fd3c1a2dc`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f1b673744feeb08dd29db12e7fe91b42e97ff17b75091abf30fc7064bdfd7144`.

I independently replayed 2,236 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `526fd136eac10bebfcfcb27e49b7bf9bb8858ba5bba6e0e74b4def48f9a3c9b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `09d72298897afb2c1301f595a8e8f893e2cf918e272005f8c6192b4195b9bfc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f41cc54e4b51f4585c7299fd17807bc4e4e8db05f91dc440777ddb2cf417bd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a98dbf1c453242a231e4c7a2930cc93830e224acfb4a153cabcfce61e8269492`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32f356c2297d29d3789dd1b221235896d262e0b4d50bd4bc30327a425d67e985`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bc30aec026ecc6192511cc06313f0e29a6be212186d8cf168a5a5834b1e83c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f2097e5b129f3aa410318897fc52eae33100a28545ef28a63a574185b259db1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2057d44a512480cda6626cc00ba8e5fb25752dbfcc02d2e064be6ec294506995`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc66e1b7a075a2a2a8e0822eb27b4cd29a86c4165fdead061ab306f087d7b0a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `61b435401730bac3dabb665a3a6fbb4150be620e949b6e7807fdd74c1044cc06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `326606612297ca23d2e5dc2419d876a1a4d8a74eecad4a4b882aac578ce0ebbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3c3f17e6c7239a1241534b21b2a63f691bc03d65772159fc38aad89aacbc7cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dc17534a5d47908635067050c59a09cbe4c8b1c673ab7f78ba003e077783d25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c0cbf0a3bf8435dbf8d17130acca7f18a5f0895c9a28548c3a883ca4e52741b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36cc9335b0af156d603c1140310209af60ce9be2aa83f038021a6e4860c1b5e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7200128db608ea5ab71cc0bc2fca0568c58f6f820cdd66c0c8f22e3937c10d7d`.
