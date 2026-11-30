# Independent review of `go/types.Pointer.Elem`

**Verdict: FAITHFUL**

Reviewed author commit `2bb9659` against Go 1.27.0 `src/go/types/pointer.go`. Reads the existing base field and faults on a nil receiver. A zero pointer object yields the nil interface.

Pinned Go and Lean matched 300 representative profile rows and 60,000 samples using seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The reviewer control detected always returning a nil interface in 3 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/container-types/review` after building `godiff-go-types-container-types`.

Lean uses caller-provided identities to represent identity and reference preservation. The pinned native driver separately checks fresh allocations, typed-nil inputs and receiver behavior.

Evidence SHA-256: `d426dd47b0d0cdfc9542a972f4403e5c85949565ca90f140f0ab8d120d047309`

The current Go 1.27.0 darwin/arm64 replay passed 60,300 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 3, 4, 3, 4, 2, 3, 4]. Native checks distinguish a nil interface, a typed nil, a shared input identity and a newly allocated container.

Previous fingerprint `7b8a753a44331610c2af135680a8f4696d034ebe54734825ea18dd929349a01f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d21d7d9363788dcef32325b395d2b06596f7ad21ba0d931b7095aa81a1038b42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14a149c7ecfea4b2af2855c51e565232e8a2893837f64e31d539849d0bc34627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c0f19317b88cb59ed65b5dec6b64ee9d1fe5223bc153180211a9151d8718108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a31dd83bc10cfe1c83bd5b8a04d3398dbc1c16f81748775600a83b11c0865907`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `68c969fccfc3b3e8f005c32a50a030d4470886e98c79af0fdee6e5f6f856e317`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1cc32a42099593d5e2ca879ad7ff0ea1f14314ecb83ebc5f3e3c13ce15970e18`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5afeacabf3704ea6d6bf837f8d5d496b2f51f32765c07285722d995399b8396d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b9b25cb7e2b4a1d52cedb229f95468c4dd0e4a1277bed093580f1d1917eafab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8d18507c66abb9ca6165f9729fc0e4d6ec64b93a4c4788b8f2bbc83831ab41a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `212813590391675fc5712360e372c23e8d9adf4b784b8f87a59e6fc11c0df2a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6b60764ffdf9008fadb7a7a22458b5df5eb4c7e2d742a03bedfe7976d2f6f0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d1211825188e50e4482c9bc673c8a0fe4d9145619eecb91c8b063f89a5b7d0fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b4f9909807242db7d81bd3af6d3a88d69e801cea949b354f1958af7684d4c712`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3b4d7936c05ded35bfcde429bedccea044f7a36474aadb7fb4fe037b7d91131`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f4d01dd47cf87c5044b3353d6776f7ef714493c67dc8fc67737301419f177977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5e7709c3ba4f68d8a976e3429fe0d337fd11c4ee2cfcd9a35b888d0efe4b806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fb1e8f80a519eb3c85019361d22f4e75662d3ae6f965a49178207595eb9bc7a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f879b6f1ac44406cf2cd49b4a586036fc897d8d4faa7df2ca39c33e94a628bf0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0834e2507fd68cac37be4ec07ddcad4a74c1f0737323fcc7ec4bf3dda6be3e19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c885f9ab218722e898bcacab62196ca946101f9f6e6ce71678d315469f8181c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ddfcb3c986a22305d2683361e724c4c537603003453aaa8b5cac126435dc42e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9a1f4d2c5f1d3518952d16a9a76b76ea62b9b15b677a4b1dd5c4ce43dad27db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64b0b0f8978c70cdc365d57b21e876d50122135ec5aa5d6afc24a84f049acc08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d85bd0a2805326168fd79e7c9f63128c194e97912251994ed327e90df6faf9a8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d1ea3d779782b463ae7f686b19ecd8934dbd7de8b00608c79736fdf6a5cd343`.
