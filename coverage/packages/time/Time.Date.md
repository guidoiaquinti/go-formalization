# Independent review of `time.Time.Date`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocalFields.lean) · [Comparison](../../../difftest/time/local-fields/check.go)

Evidence SHA-256: `bbd98e8b6ef53f0346a673755c23d621495e119471101f258e7edaee850df310`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d96845727d87e2a3ec8e06c2d10aaddb2be357bd34982b2b3f7bbf479959465f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c458b20c38a5ce8be30df8f17bb9cb4d27440dcb0f5e153bd059cacde41e6ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3c1d9af9930235669856ebf4bf201d5a6f4cbf69ab23f11912d98d96b1371a68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a9dafd420fe7f62a0d24dbb1ddb105b83647c5aeb911ff197a571a32fb34f3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a3d862d5303b8a8cd824246c3d7fb48b8a00f7ac66b42f7374835f0a8b489dc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f055ff38f0d8c2e55f95c2d431a6333d52b937d8710ebca3f84a9ec174cf462c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4c3ab9d8b4d625e94d669466116caa2a89bb4f95c39aa02e293be2c830b1966`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `355cfd01f1dc01ddb6c473f95666b0781d927f4982ae9dac0b0c527c2f744815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c1f9f4017f125b099efe918899a737780c293578b15b4b953e6506ef8c825fb0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9217c4ea47199e409912fa89d8d05d5afb9e971f706184266edfdf673ba18699`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f74df20426b34d3daa77e65c1535ea3e0ebdf3ef3723e868b85d17391009415`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee670751a7c72dd1bbd8c0ba555a3e8f4dc5f6b3634ce4579c2c4b851f2caa21`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41ee95b09c7f30875024f8bf9ca75f6e12d123c3bd7db1c70c3154dca7ef1251`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab23de5ad8ae583fb4bcdf5e80a4a154a5904d2ae0f89105364c0ef185f92815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `912aa44051fd7ffb3c343de1ceb0f3bca27f2c623675bf34adafae445b5f624e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1fd8f4645bcd097d3611eaa0803743a9b4dbf5eb465e707b403f96c5cdd98bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d4da3ed23ba7af767d9f6c331489865d82621cc86c27cc39e0b0f327d2fe9eb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `005874c9e517118eee5f4f1cd5cd28d8e13b1a48ac684da9b0e3cda8407e7e55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e5b62c1cd4b4bab3b76df846e50b3d7bdc5556d1788f968c220e22af26e5023`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f387e274972e70a3f504b2a944be1b785196434d597aa3e1fbcfe5d0ad8e516`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4981fbce87f21f274809f653335342f8c6ef77ba0ca1a34405c8692a32cb838`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d0a0eec11d6970f84a1f0ccfa4c0be75a76bb15620c9760ce04ff00dd438889`.

Returns the local civil year, month and day. The pinned source selects UTC or the cached/resolved offset before unsigned March-epoch conversion. The calendar and clock fields use the resulting local day and second. I checked the half-open cache bounds, native integer conversion, and the correspondence of this field to the registered model and theorem.

Pinned Go 1.27.0 and compiled Lean agree on 3,672 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise UTC, the epoch and a zone transition, offset crossing of a day boundary, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/local-fields/review
```

Previous evidence digest: `ef8667321f38cb940c8d75b7da459c6d26a491d0ae2840f564e9b446a8ff2d95`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model converts the day containing local absolute seconds to a civil date. The literal rollover and offset cases distinguish treating the local date as a fixed epoch date. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,672 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8c6f894254b55d7b6cb3cd4f8000aae3363e21b5f7046753d7c870f0023e8c02`.
