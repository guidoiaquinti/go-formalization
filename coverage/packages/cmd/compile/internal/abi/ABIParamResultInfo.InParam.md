# Independent review of `cmd/compile/internal/abi.ABIParamResultInfo.InParam`

**Verdict: FAITHFUL**

Reviewed author commit `e048ff1` against pinned Go 1.27.0. The index-one control selects the second incoming assignment. The equal-value case also compares the exact element address.

Pinned Go and Lean agreed on 60,600 cases using seeds 17, 2718 and 65537. Four independent fixtures rejected seven incorrect observations. The native comparison preserves the stored slice's capacity, nilness and backing identity, and uses valid indices and stack-assigned offsets. Compiler frame construction, fatal paths and bounds panics are outside scope.

Run the [reviewer control](../../../../../../difftest/cmd/compile/internal/abi/assignment-metadata/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/abi/assignment-metadata/review`.

Evidence SHA-256: `ce1d01aab5e6a4e66e73f3c5e6c38196c00fbb6465e7875b79c6bc55f23641b7`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `699489a9d4c4f6e9284e1b63df11eb466d17339aedf58a8d8059ca09f0b668e5`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a7bc86214566b5aff0203691aac1d4f446b2b9447de486a5d58ccba760d4d369`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `aad341e5e4dc7f3e4a7c5abcdc533645f2839f10dcc50752c0afdfb5bb3970d1`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `804658dc0449c8deb26cd16e44cea16ba4a27889bce0225891b9e810dd7c07c7`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bd98b9f317ddd324494f2b219c9305b03d0c28c05fcbc25e03792371c53c4167`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `d5c26895bc075b4609b43734c789ad4b12c8b8604151a1081dafd93e5214fa2f`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `60c38b5f23420f53deee868dc6ed2d398d6558c62258609f759dd9ce4ee46afb`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `cf1b8559c064623c05c4b1ff1a40225b9553a6d1a06a1c6d0ada05d2a1e80514`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `e35be1d131c2461aaa177b508c7f4e89ebe10f34ed2052a363de8ca3ba4d5926`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `baf505d53844563a1b3e1f9ba54dcc98ec3858722715d4903dbf5ee51ff33fbb`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `7e8d634a9c832fd515970255f0b775e0d1a4245b13bea68c3d516cbb2ff18989`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `1c954e0ca8d5e32f659a99a84c6c5f2a4f6df113a15f5d48a5a76a5fffb903f7`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `75fbccebb8683f35618899c9c59831744a0ff8dc3ce5054afda0246eaa961cdf`.

For a valid index Go returns the address of the stored incoming element. The Lean result projects its offset and the native overlay checks exact pointer identity.

Pinned Go 1.27.0 and Lean agreed with the independent oracle on 600 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared control passed 4 fixed inputs and rejected 7 incorrect observations across the declarations it exercises.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `774fc0d849443281293a0b1bd9a724a075828b53823cb10cfca56fe277510651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `948230763b84d75b898f38ca999e9b469ea9a97a1015cd20ca34d749a30c21ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `daba167200f534f45abf9820b2241ade4426d3c1672103b2c3c51f68e1b3b04c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5dc5dbc2aa09c94fb8c2c51aa42d530faa2aa0e1839e8190beddd868f9dca7f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5882b6e0306ef1ba5a096a0435e9b24085229039c834337116dbc53367dca5b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31c3e7f0d5a3da1352d5d8061184a65e71cb358866b836f0ef4878be5bbb05dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fba0355772173379c89caf89e7808bfc9a0b3aea9e962999f387ea5573dc8fb6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `23698f70bd43a9fa6c96cb2ee0fd040d8aa4bbbc66e39b8a37614c92f294a64e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fe2b67ec6c82215b1241aa4b37cdafa8d73b9700666c1a4e1c3426b5419e02bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea17bd4e160d679968b26fd59b233c708deee54a6f1cee8bf32497a72b755e69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26d7a46650218a6e1942618b91055e8fcae6c12b5eee2620b1a1f331366340e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c53bd511e82f3bf188dd040c381b052c4696fb28d4af33da3084a644c4ce2583`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e9f36d00342e768108defed557864f320fa3d2230a2fae43a76759d837b3f5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7c53a176de2802971c6be9c9188c604e8872acb2c974efbc626cb26152170d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ed35a61156af8b829874a2578fb6397be7ee5b127d523a2dc8ae82a84d6a804`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2620b6e0662e9ce809e3a12c1f77b8b48e87ded445a5b020281126a68676b729`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79a23b62bfc17bd1982d2b7a9a569310ebde1942b4aa4a2c82202cdfe34edd16`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34efbc7ff2d9cc1aa3e44a968f53f984115c1d21c8cd923a71e9b6561de18413`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ad82417d8178c338ebbef5d918520b3c3622667302e96609d85b5a836c4f2dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9bb7ccecb82873bc3f39e3f7a1d98202b49bbb280fe150b6fc1979c42b3a092`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `571cf73252ccf1180dca180b184980328cc10aaf0035127cf448502c81487c82`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
