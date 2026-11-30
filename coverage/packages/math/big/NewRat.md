# Independent review of `math/big.NewRat`

**Verdict: FAITHFUL**

Reviewed author commit `352c8ce` against pinned Go 1.27.0. The control checks reduction of 4/6, zero-denominator panic, and a positive numerator of magnitude 2^63 after dividing the minimum signed word by minus one.

Pinned Go, Lean and the Euclidean reduction oracle matched 4,056 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Four independent fixtures rejected eight incorrect results. The scope uses canonical inputs and separate receiver and operand storage. Native checks exercise receiver identity and copying. Limb layout and allocator behavior are outside scope.

Run the [reviewer control](../../../../difftest/math/big/rat-construct/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-construct/review`.

Evidence SHA-256: `20f0f5764503e1918e7df1dbe82f95c2970a68336f33ec78cc3f4e036c193898`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `893d371d3a402250864195403da0a16dd6ea33a7fb2e410c67ef3b0750f94dae`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `06029614d1439847b3a4809b51c302a27519a4cee56d2a807944794d2bf1f22e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `32877fe0847fd7c1cf012acec918201b4ee070aa90815c0d277e40a8b81d61a5`.

I independently replayed 4,056 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `a88ad8b7ebdd7ad0180b707a5b39ddec436ec25c6836314c59b7f8241d1c9418`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10c2b00b27f88d6dd679e1ff87aa4f8c69f7ada3f233f9a6822a5e7be9943da2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7dbf4b6fa27d1e2bbce58eafdca266170982ebdadd3ad3048ba613ae816c8dd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `347d1980adbd64b43860ed5cf56d827d4adb30f1d8276f505d1ef38283f33809`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7ffbf28106b57638ec3b7c2de17f51f8b26987912c854f753246fc77522812b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b749a4f38a49b86da73b1d1530b4a46fcd6135b22e99c9e9f0fedd68091e501`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f418b213941cba328f5d3b9bd47d8dfdd99c79bb7c4d7aa5d052643b537fc41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `022f8499a28950cd849282bd443b71171074223f74e724efc7b467ba0fc31661`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a7fdeed6c1b225ee4fec0ac90bdae086077d9374c242010270a3826c4f446471`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `adc96c0fd7f9f432850777dfbcc1a33af5db85cdd50b70afd0ba9f0a0523e253`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b99bc0f5d3685c61ac618d28bd573445e27c1745ac68f203ca7fdb43da0054d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b51a490cbde52d71c7b3cc7548fa016a69db4270d5f8f25dd083ee3aae4cb9e1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f67f2e25cffdcae0da96aa517ba95f49803a7c8138c8d52bf5268c4064abf66b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `093c9dfa64eaa4d102091694f6f493f1ef026f546ef7103992e68680e2eda68b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48c4969993f321f111fd2f67e43ff076d03e436666cccc389ddb4a7bd0c70c33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe2af618ee85a12b9486def4a11702f3224c1a5eaa92d0b5d428e8ecf80b8c6a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4779cb7d2dabebf9f748c057ee501a7c801827c363215ae39cb29ef35879359f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a69f5126873b82ec3fedc37a8892c673f3d10645145147d086fd6ab10ffd8c25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6802bef1a2736011b7b55bedbc6fa6d4c57345ba8f4ea27f28d8db4df79d2de2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b98be83b7f52d28b91e0b028caae9360ec78743d2f6242af05aa49d6ea91b5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `889d055d3b363a69f0e7e8b7c8cc5689cdf8803a5d27f879a0b19f90542e0b86`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cab0c92b96c685870156d7a71e3bcb4d46b12010c0216e412014426d5cd45210`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dab24043cf81aeae70a5a552b9c2904920d7d7bd7f80be745e8e5280047def95`.
