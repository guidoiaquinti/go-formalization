# Independent review of `internal/bytealg.Count`

**Verdict: FAITHFUL**

## Pinned replay

The full `internal/bytealg` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Bytealg/Count.lean) · [Comparison](../../../../difftest/internal/bytealg/count/check.go)

Evidence SHA-256: `0b471a3750a0c1a96ad5bc5328172f6b2941a31ca97ea9c6ff64d0f762a0c9f7`

## Independent review, 2026-11-28

The native arm64 slice entry forwards to the string count body, which counts equal byte lanes and handles a partial region. Lean abstracts that implementation by comparing each byte and proves the cardinality of matching positions. The direct entry was checked on 3,587 boundaries and 60,000 samples. Counting only a first match and iterating decoded runes fail five and six of ten controls.

The registered differential and strengthened reviewer control passed with Go 1.27.0 on darwin/arm64. Sampled cases used seeds 17, 2718 and 65537. The preceding digest was `f06ab945eb6ee5f74c49e543bba85ae89be35700c64325cf43f2395583ed7050`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d961e32fdada29666e087fa0ade64da38dff0bbd5dc2931ffad97d32b12d9fd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9169e3837e2ab80016d3dced7512498b4e613fc998c1bd511f5b873838b4be0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6322c5068fdb03ef5933684454d69a22967e72b74b02db61006d59af518c9e60`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99c0c5f8e075348babfcd3cf7510136716b103f3ec5cccc51b8c8e67ac2d2156`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bcba585146abf2098205e0e014193908e732e7b48f2bf31cdbfce968a4fcf69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b91924a4cdf250caccd900017490251ad94e20d9317835cb5b408fe2404ed2ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `721286977c56670157a9fe89efc01978b8c3f0b34320b8e95ae6bbb24f4fd8d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0fe600a36083650d4622ba211e6380348cadb83a7e3edb41963b148e3e10ec1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00fb736c132b8629dc162a3b571b983a79c54cd9bdfe0a4d841a1a2b5eb6cc0f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b015031c91fb72353944b690094e060da634016e33aa085fbad6d675c4dc984`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20a9e9d7acee4bb09d6c9b3fc375133d800f8d17d3f111b1ef7d033483d5c3a4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c7ce5f046428bdf12bb2bb30c5bfe0b87005ef29fd8a9084c9f0a7a11dfad39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e41a5192498966a9c4bf0bd4e6fbcb1e238cab93f3247aed216b1d59540468bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2dc908f18322ae427b43e716e61ccc91f80429084faf47f13839ada481c6d7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d224d372a796151e1fabef735d6fd1873379ecc169b6aaae3566be43a3fa5222`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d09d5212ffee54f55117be907bedd860145dbe930658b585ce823f3e27682d37`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8ebc4731dadaec6f85ae1f222d16294cce828d5af34e1d0749e1014d83dcde5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f47a3fb721d81c816ce0cd836dccafd086d188d86c9f05f7a0733ceed72ddc39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88099ead42a45aa0b39cd1975deef8e5be897ac130b7ef40556a6e0f939bb876`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94256512c6fe7f4b343c51d723426eb10d8fa4fe5edcffc85c2a0aded986c223`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3e94a8cb758a5cc453c00da5f63707b1d80f679b366ff0d7f0c10095f191355c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca1fd32e67ba7593138ba08543c66912237151ad779b6786e0c317673e90789f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ba85f0c6d58024e1565fce075ac4af08532dc5570c43ac74ce10bfadf0b7e90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1469c494f3b2cb6884b23555c508d9a9b2b506cad4e411681ad09e915b184437`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5af3a4df4f20445699d4342d1466b6ce7005cedc3720ea48c64fec4fd1fd61dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bce3feb908d79ece23befa66f4a28767e80ad611d0f05a2b977785b0640a0754`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b67ade4471d962f1ed705b22c2869640b6d61c313f8837692d60dfb86d699118`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b14c013dfa4be881cbb5176402243604d70ad9371b47710bb8528950ddc3b86d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `99018e26e48503c20913b276fb5b22fe501eca1425b527d7f1b116408dc7f3bc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e8a8534aec2bdbbb43ccbd42298ba0f3f3e79d4d2272359150f65d58499d789`.

Reviewed 1abf5ea against Go 1.27.0. The arm64 slice entry loads the actual slice length and shares its counting body with the string entry. The Lean fold counts the same raw bytes, and its proof identifies the result with the length of the matching-byte filter.

The independent control checks ten fixed inputs through the four actual pinned entry points and the Lean models. It covers nil and allocated empty slices, byte offsets crossing the scalar and vector thresholds, a malformed byte adjacent to valid UTF-8, and target-filled backing outside each view. A rune scan fails the C3 witness. Counting capacity rather than length fails the empty offset view and the vector-tail cases.

The full independent replay passed 3,587 boundary cases and 60,000 samples from seeds 17, 2718 and 65537. The verdict concerns exact count on the directly exercised Darwin arm64 profile. Assembly layout, memory access traces, timing, and unexecuted architectures remain outside scope.

Run the shared reviewer control from the repository root after building the Lean executable.

```sh
GOTOOLCHAIN=go1.27.0 go run difftest/internal/bytealg/count/review/main.go
```

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.

Independent revalidation confirmed the pinned source correspondence and replayed the registered comparison and reviewer control with Go 1.27.0 and Lean 4.35.0 on darwin/arm64 using `make diff TARGET=internal/bytealg`. The verdict applies to the recorded scope.
