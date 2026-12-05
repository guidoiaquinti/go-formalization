# Independent review of `time.dataIO.big4`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DataReader.lean) · [Comparison](../../../difftest/time/data-reader/check.go)

Evidence SHA-256: `eab398582384972e91367d9b7bffbbbfe03bf624dc9ba9de78a3118c3a0cbae4`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62e79949bef1cc7fe29dcfcd416fbae5ecb0ea75dff9040cf20673dc79f1a78e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5aa93e88baa3050ab8962425aaacc1af4f171577f7c694e75d0b4a50ca1aaf06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c09a00a9aa7a2b77855fc940eead161351a423404b5cb854c5fac17ea3e04356`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9590693845e4d2cbb529cbd96b3af3e938cdf16849fce6ffa40da02bb2369b9c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3b5339b792629e0f43095e6c96a3ef512ad24db16a8dc406e3d3a6c60cce42a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81db7e2d52793f903274968fd68709a98c3a5f1ca009547e1d075ce70047f92d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `443cde086f59594bd986ba164f4ecb4323204ae720c3116f16a0d8d623c653d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3204fca429d321e10a1e1dbffefef89ed0d35e749c6e2d829540b1d1b187d412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7767a0eaedf031e1c12c2363d68d817e499f68dd6e166f204cb2fa604e14e1e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9e2b0d834181de81eebeae700317c339ad10cfa3914ec081d070a9f343e54dfc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f41cbebaff478d805cb455c0a463e05f616a140053407553507499372a055f1c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c31657ceefc66f0d86e1a42429ec2a6b4325a796663180374a204d90b84df3c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e2832f3c627573b51fc2b19debbf6fe8bac65ed6f8aca9e39e7e98b385be49aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `33182bd8351b27101653a1ae3df027e7675749099b739dfc4bee77d61229cf00`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6fc459b30482f1f801017d72fecebcf5559c1e0a9a1f179a44717be37df9e5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `944a7eef3665a7437875aa94a33beb7439d5796b67c8ad6b3f6fa1ee5ebcdd3f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92ee9bf762fdbf783213d8c49f10c24ab9eaa1c3915b79856da57f5aa8f9153d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8354aeb0393f47e6d52577d67ddd670d59d456ef26765465e0c4c4ccc04700b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27a113a4b251ec3fbd265b4f1384162cafdf5d0bc7e3bfcf9f0137e4c106aac1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `48fe95418b73f15159a31ac6a2353a91d3d7c7eaffc975df2eb7530e495c84ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2fb77d8a1e3899fc55999dbf682af8eb9c9e95b7c0241059c7c0ec7d08ce77da`.

Reads a big-endian 32-bit word and retains cursor and sticky-error semantics. I checked native nil and empty slice handling, negative-count bounds panic before mutation, consumption on successful reads and sticky failure on short reads. Integer assembly uses the documented byte order, and string rendering preserves raw bytes through the first NUL or across the entire filename as applicable.

Pinned Go 1.27.0 and compiled Lean agree on 23,040 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise a preexisting error on successful reads, a short second big4 read, a negative count, nil versus empty, and signed native int conversion. The reviewer checks reject a changed result for each declaration. The claims cover bounded in-memory inputs. File loading is outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/data-reader/review
```

Previous evidence digest: `b0625560142e19b9d6d903a8f7ae1bfe5dc55ca44e61a8888b49c1a827d6cb8b`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper consumes a four-byte prefix in big-endian order while preserving sticky error semantics. Always returning truncation failed two independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 23,040 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `9ebf22c878d5e9535e0aff2735706e409bb7f61906cb557a96c78cec45af765e`.
