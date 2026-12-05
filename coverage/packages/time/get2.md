# Independent review of `time.get2`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DataReader.lean) · [Comparison](../../../difftest/time/data-reader/check.go)

Evidence SHA-256: `a8b96dd81f4ea793d388219560c8995df41942a41706f5ca607f562bbfb74a88`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f2c488e20833479d65a180c125010b23a178434f6697c2faed8808b1c954e184`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52d2f935200d1b6d29cd823c4efe777ec580652472ad55f8cb265706d0ff638a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `813670794eb3956227e832187db895cb642a20eb0a657aeb11d5bb5545d32c9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8dd7160f47a190131417cffc7de508c0510817bc8dd3b99958dd1564d2791f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `53ba79329e78636815ff4ff94fd81964a471933ce92565710db99147fd6b99a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `46c6513d484cfe6d414f43e8b315f5877507b82b67f36c0f7d8026d22b18e3fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6c53b23236d25b418d4cbbc45df08b745d6a361b2b734c66bada3ce5cff58fb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd804e8753ae392c9000c447c1d66557afe42ec1eb419d1fcff660ee8eb48aa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c6d7f4388e781f42b9d5dde382021098fe868de3d932f38a28cd343f6dc8c94`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d50b38625a0a4656dfb6f8641f56ff436d193307c182c39a9591ef784e6faad2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `36392be8a0b489e0b31e9df3adfed8a2c871e93e3e1e3805c4e0ee9bdda46ffd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f02ef58781b5badbd1410206531c42e7e617470301acf10433a5ad1876b7d034`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa74d5f1f422019dc777bd2b7e43cdf2dbf6ae4baa200d86e05a88ecadd4d90d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70179b9b840ce587c83d6bf6ed899d88515014998d78eed84ec97e7f233091a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `59fe07a83695342b645fa57fbe0a428b077b9f5e3ea83b78b761aa54e5da0f8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c216aa47a477a8e920dc2a1bec5116a9bf74020bdeed16905136edfd470a08a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae3e7cc585966c65bf779e70d98cadbcd000893ba0a1d6aec792c3c6352928a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfc72e8dc51fe8310732c2c6c9ee4b1100effd08bf0dcd4fa2ef00a6b02b556e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1d915e9e12e6a1c6acded29b46ad4515792da4d96af5eed89534dc9be0b893c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ea5c9e222f8660f63b9d569644c47dfda553553131a4dc97df1d1beff16a165`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af5b9649fe650c498dd07de5c020d4a7178560e1052d137419a414beff78ce02`.

Returns the little-endian two-byte value or zero for short input. I checked native nil and empty slice handling, negative-count bounds panic before mutation, consumption on successful reads and sticky failure on short reads. Integer assembly uses the documented byte order, and string rendering preserves raw bytes through the first NUL or across the entire filename as applicable.

Pinned Go 1.27.0 and compiled Lean agree on 23,040 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise a preexisting error on successful reads, a short second big4 read, a negative count, nil versus empty, and signed native int conversion. The reviewer checks reject a changed result for each declaration. The claims cover bounded in-memory inputs. File loading is outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/data-reader/review
```

Previous evidence digest: `6120b7bc93d42c8e8c26d8567f7d61b0f431c657af7437f9afef7a7cebf384a9`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper returns zero for short input and reconstructs two bytes in little-endian order. A zero-only mutant disagreed with two independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 23,040 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `779981a147a1689221e7a5d52d20aab21e2af78256b9d9cdbd77171056bd3691`.
