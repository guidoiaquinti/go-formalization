# Independent review of `time.Time.Second`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocalFields.lean) · [Comparison](../../../difftest/time/local-fields/check.go)

Evidence SHA-256: `2d6e4145460a3fa2464b9d69906ff7f2d8240d15712fcd112a5ef27bf76532d3`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ea7152fe719a4b2568a58ee09f641f0f1c660be769696bdb6acc6cc6052999a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1e0294727ed493017efcff82319ded986dcf5553c27c3115ee4040b57664be6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e55aa836aa3b557291559d02427c6d96e2e2537ce0f16ae37e630ce15d26f6fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d70dc82f57c9debac07e9bd7045dffa297facb596edd501eb426d71a7f2e2676`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3e7a57efcb334589344c0bf872608edc557771244f92ad82cbe48ee5c865763`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79401a0405e0d59a8f47ad030efe51ff776c8f9c16cb71ce55b382742a4aee77`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f8b214a2cdd1e5c043e7ed1eae9a8fa89436d1b4c44e2b04e0123f4b05748cb9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `898747309c580a5fce83868604d5bd8fee23e13291cd84c2f8d1c98aaa50736c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37e87435519fc0d89ad7886c0ab72a971ed7bc4ef418b7fafd7e5d0d2a382d0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5a298d5855c441a47c4166d8aee3352cc26cf925e9f64066631103c12762a614`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `102f08079ef92a16006048d4ead24afa608bdeac1e2fa52ce9ed41f83cafe322`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bf765406d090dbe14d8bc4aff91418067fc9094c379cc8f2c9d661fcc6480594`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70e6dbbba20afc93b49d27dc39a8b40212fd630964435828eb73efebe81891ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c68934fabea8035a8aa075a7f00bb45469e374e98bd49d35ee8800b28df9f6df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ea02c3df03cf483ff4366285cf772be72512c39de91cb05e01ca19140c7a7825`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb4b959e7037d066ecc522166377e77297edcb6fcc4882af5743c23d74e305c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `edd12ee51f485928999419112420f57b9855b488623731ac32e6fdcc33d1c259`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d09b72c55092a37086cb3057b60aee9611a4ad2d8682f1d6701ceedc77f8f81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6540f318cce5a1e70e6e1d281d1ac8fb74862d88cd97f57475accb2aad3fbce4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43ed2e19c37a40843d5ffc5976c96918e5257e5893779e05b8ba72a4378a0d9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `43c87bd00f6d52f2fd3ae17be557d94eb37b7e6e1f210c07164e22683d5e9a17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `90c89831965199308a5e3fff4820e0283258f94385434fae1e0eb15b203a794c`.

Returns the local second within the minute. The pinned source selects UTC or the cached/resolved offset before unsigned March-epoch conversion. The calendar and clock fields use the resulting local day and second. I checked the half-open cache bounds, native integer conversion, and the correspondence of this field to the registered model and theorem.

Pinned Go 1.27.0 and compiled Lean agree on 3,672 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise UTC, the epoch and a zone transition, offset crossing of a day boundary, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/local-fields/review
```

Previous evidence digest: `b7cab8e55153e6bb29657b8fc1312d2beab31f69f99d1abc7eb95760dd8cda58`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method reduces local absolute seconds modulo 60. Independent fixtures include an offset with a nonzero seconds component. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,672 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ef00b6534f5186a7629e28630a175e62361ae90553f27d01c7425b286ae1967c`.
