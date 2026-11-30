# Independent review of `math/big.Float.Sign`

**Verdict: FAITHFUL**

Reviewed author commit `1c2e687` against pinned Go 1.27.0. The native signed zero returns zero and negative infinity returns negative one. The scoped Lean theorem passed the axiom audit.

Pinned Go and Lean agree on 2,236 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Six independent literal fixtures reject thirteen incorrect observations across the batch. Native review ran on darwin/arm64. The model uses initialized floating-point metadata and normalized finite mantissas.

Run the [reviewer control](../../../../difftest/math/big/float-observers/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/float-observers/review`.
Evidence SHA-256: `e7a7727935ec1f3f8981f25e95af5170571090699f24b6d00b54c3b30241ff78`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7b092e1644615fe38deec37d2217880811aeee349e61fe886cbb7da0d7580207`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8dc3aaafdc95a71316e1e72b12555366dd45e2cc7522c7f4569b94507fb8736e`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `8107f53355d7c1a4f16897196a6114933839df0ce474567aa2dc49a7e48193bd`.

I independently replayed 2,236 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The independent control passed its fixed fixtures. The scoped model, Go check and control match the reviewed files. Previous digest `17077feaf94d519c24647e075faf09685148ad5e5d3a907c71ec22620ffd9f96`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04f0623bf94c7030789b7435f5172ab71154c062364995b35eb30e5bccc41893`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed319bacf89be3aa38a3b8601488561c71e553813cc1c003347e2cc91728d857`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0149a768c77ed43ef57cd24ba2967408409d94c2ed10f948f6d1a2b97ab9f199`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d1924a4f4b535e9ecd7b4c503e6ad194f0a13aacc2cd56b1f801d730db6f91a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c69d2998cdfce32f419500103fd8713d4485d8c51a7176a1fec38a2b4cc5f892`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9c0f9abbae7b2f9381e84bef1ff27bbe1dae13a0802684373fce2b5bab23eda`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5a1569e29b7971e89af9f24ba4aa042646b724b4a15132d69e8cf9852e18a73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aaabeff304ffa06c09aa83476efa2c86fd4463311ccb27c2b9a1f46b0b93629c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4109854b3fd36b403cbae97d689b2e0b63b28d500c626c44d1d12eb76a79847a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9da6c394b3b8ba6ed128d119f9ef9c2737022e74dc9633eeaa7ba17a4cb366e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9952cdc1277e8291ea56b02600b13b0401859dd2c33f3a5f624019bf257fab9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3344e694de68b0f713f7ce6eeb187f511138347159e9d47939817da925be3d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f2a904df144ba7eec329c4237010e97b6ac6554e256a3ccee023fff1fd3495d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c130a0bca81c1a0aedee2de84a210456370a31ed937f9b6bd06f605118d49dcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f8512d1930fe0d147e3e7abd37d5d135ef7aa8692f9d683e038fd5df306f96c`.
