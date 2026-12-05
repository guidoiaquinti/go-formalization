# Independent review of `time.Time.absSec`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocalFields.lean) · [Comparison](../../../difftest/time/local-fields/check.go)

Evidence SHA-256: `1d644319ad1731832452d02a869c762f97e8c317f8d5de230fd86f5c91242d68`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa7ca9757c5982e9e7ac11eed016e57199b0156fbc0f57414716b473159ea390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e0cd47b39dd75bfc077d84fff87c45d98219a6eff5d54991da2ed9695e87452`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `425ab66b4598cba00586bc98054a1ee8142355c0935a6bd3ebf16b31250c0855`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4097ef183725905f4ae59003462889bbf69a6d246674e74cc00e59fe5080d33`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0f1c16d7a660ea22cf62d0458c448008078d6f4e02da6efe9db702916246ed26`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed022da6c8a67c33a29dc74ac68ea5e8540bd0161b62a7359a533a120e6cc82b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22fbef90257f32939378fccbe72cec2004a4ae1d3219d91b2d1f9d3399bfcdfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d99764f131ebc1df5e57e03cd429a4e370549930e18591cac4c9ae522dfcf81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1e7a5f62afe46013c2a559d724583a92e74e140ea4cb14539a14dc887daefdd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ddbe67481fc5754b9dcb0e04fcd975b37b36683b97cdce0b0e989fa0f9a69220`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `19bf6e67cf88cffe8e9c5db01d0c68644f633cd70d143a9a672feeff2442406d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `03a3fe8ddbf2d21b4e8f3245bcb9f6f190147f7d6b2881ee5182b692c6277f81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88896f245ca0c6bcfe408b83cdb583ba5a93c8256f5ddb1ccd8013280cb95323`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f1d477ef37259ad27f90511ac906897899c88046ceeb159c0247db0ed15b75b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e17f790e6d3208427e95772027d6b897f42bcdc7aa3972efc1f89fe277f88df6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d2690120be5f791b2b60b31d6e08ba7adb4b581d54e0558464af68e924e4e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e23ae534f708b677eeb8bda6be08173472e29966efa72b4514bca2e99459b1e7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d99b866784ba82af7804408cd1a25276ff2c7f0f6a7dabea2e1156f9c7dba140`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4f12cd62a44e1e77553b41b3c01f15622d04fffb6cb82616e73dcd08850d0ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c2685263fa36e98c59ce9f0b290397488e220305c1719ff24d088d1c6319d280`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a97af56eea59a3f08bbdc4d11414e4982b811e626f6d735fe75f0244c1424f12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d8b3d3ab0f904862c561f9afdb3349913da1a00a2b4fe5eb899684e1fcefe59`.

Applies the cache or resolved zone offset and converts the time words to unsigned March-epoch seconds. The pinned source selects UTC or the cached/resolved offset before unsigned March-epoch conversion. The calendar and clock fields use the resulting local day and second. I checked the half-open cache bounds, native integer conversion, and the correspondence of this field to the registered model and theorem.

Pinned Go 1.27.0 and compiled Lean agree on 3,672 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise UTC, the epoch and a zone transition, offset crossing of a day boundary, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/local-fields/review
```

Previous evidence digest: `6b18c094d85dec482711a6a0dedbac6d6d32df989b87cb87a2054242d0ef2988`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The model decodes Unix seconds and selects UTC, a half-open cache hit, or the supplied lookup before adding the March-epoch offset. The control distinguishes applying the epoch shift to raw ext without respecting the selected zone. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,672 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `db6b5135b28203673caac6dd6aa26032135e6e4a5b04558df789df242d4baddf`.
