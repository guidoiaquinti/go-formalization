# Independent review of `math/big.Float.Signbit`

**Verdict: FAITHFUL**

Reviewed author commit `1c2e687` against pinned Go 1.27.0. Negative zero retains its sign bit even when Sign returns zero. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,236 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject thirteen incorrect observations across the batch. Native review ran on darwin/arm64. The model uses initialized floating-point metadata and normalized finite mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-observers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-observers/review`.
Evidence SHA-256: `8db896defefa6070bf59639f6370b9d3dbf8876590ae288603e49908a98f5512`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f016a449756b542370f8047b39c2c4a4280e57c5af9fde97e0d3000d75d774a3`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `3084d0015e0180e3855bb9607073af41fdc920a0400383272c2ab617fe2135f1`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `61685cbc22290f92c3c88a3bebd7b1d9c06c97cefb697fab2e70bfe8d56ab66d`.

I independently replayed 2,236 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `3571266b98970390b8e243dc65a3d2484188253385cd5d1d2724431534552c6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94b643ae3cdb95692d5cf67e1b40c97923a78f5009a2eb78459b949e32f78cdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `356f7940d80698cb1455d74ebd7016198b16cab9a984974de15d30796bfd5fd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8bc36635ffa4d9376f653de67e9cdd746b5d8ac09ce27322b233e81950f6b803`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8b2e5f30fa82f8ece1ae3063427cbeada79d63850aed4c64d09dad59098213e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a3cb25a553f1ea325e7961c67e4bd5a4f59d4c27caaeff361fe741da7f34e94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12eb466d0b972e38a5217434733c8472b71091a3906c7216215b3b42f9ceed2c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19b1bc15e9cd473f74280f369c26608e5a674f6105cb8f054ac6b08104923959`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0883e5139bb86e6c8c6c62322b6373f33792489f5aaf424c76ab755fb6de3986`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31186f8ba9c6412fe8af432be0e81eec5904e396964264974d16da718df885a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5b27cbfb4b9085602ca710cac392c1d378c39ebaa9e9e3df25a1db7467afa27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `71cd8cec51f157865d75815a4e8bf846fd27558c3676e533d1319cb0f444a359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46e3f925e15f4df81e34acf4c585bb7174e7b2fefd3ecff55e2fac22a08c018a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8008d050893b191ce36fb125a4d55072cc6069d7dd258896dac884d668935590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2259b156a931b672b8b8339e1b72e2f5895e6f183162e7b7a8b94758a04e7e1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd09da45b4a379cb411509ea0f677c1d9181a7aab557b9a65eb01fab2ac2ff0a`.
