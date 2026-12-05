# Independent review of `time.byteString`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DataReader.lean) · [Comparison](../../../difftest/time/data-reader/check.go)

Evidence SHA-256: `927b1fca4ad4037965f5b3530636b3880dd9c3219a6b75ba689027149c098536`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cfa8ea0e8b91772986b3bc2112ecdf93685038f1c0345e596d54303813a92ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `201bbb6bf1cb6dfb98e252095bd6ddaeb2b54342f7e60a7c8106f15f01d8fe08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6545f0ded27e2d27399d17bc9b83eaabde9f7868ff411425ceb657ac5aa264ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f1c8d281db21bd4b5e3c8203ddf7c5aab2d1f1cfd4e7ea53a08e32ea21d9feb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e3ea2b43581b0580a422b57cbb849da197bc851dc82e13b39180ff53d9d5b72d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d07c8e3937c958349963505983be9cd167936f0d45acb35d67b2179b9b8dd88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e48c0b0cf34f66076bbd84fb14572a073efb52120c64a5c5e2f43987a115fd88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7784709bd1c944f7beb22afd9acc9ceb2bee5263665dfd726c54c6539a31021`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e50ca0ce07934381b71d19a1227c14c6f1a33ef3dcb5eea21ea4e1392a4403d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a9e0bc2916332e99c8ac0f2aa64b3f98d02c0adcd09b75e5122cd542601502b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5792ab817c7cb80a68bd569f42759844e44b7ed37a3a357177cb15aee852d7b4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a955b9dd41f26fc2095fbd9359de2dadd516653a133d4e818ff04c5f8dd69cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `487d3ace2ee77a80e84006523254dddf8e30eed090115e35090ac3901effd4b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1951892555b7f295bd9c701634e1687fc52a359faff5d23c453518e00d5fd18d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8492fc27d70e7ab6a30f9a8110eba7d408f2bd56dfd725eb787d7fe8bcd4761`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8519556f28094ba15d2c0ba7b9c786ba576d29a8758af4f35729bd283ac868c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3555f670b27ae127bac90391c568db7104f7c9f0d4ee67815cc9aaff64ff90f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c4c206e181761b7831b8b703e7a5cddacdcb4b71adf0929d9c0bf73068ebf71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9df7b42d1f55f0a5d214b1a909cd39a83e0ea285dc9468ab6f918827f56fdd3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7961734e062a12a347c36e22f49dc62746dcc1fc0643a272b5de58a88791f38e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3f15edb7c6b0b5c18c468c4f7ce19bd85ea43bd82d673981ac39c0c8a9696076`.

Copies the raw prefix up to the first NUL to a string. I checked native nil and empty slice handling, negative-count bounds panic before mutation, consumption on successful reads and sticky failure on short reads. Integer assembly uses the documented byte order, and string rendering preserves raw bytes through the first NUL or across the entire filename as applicable.

Pinned Go 1.27.0 and compiled Lean agree on 23,040 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise a preexisting error on successful reads, a short second big4 read, a negative count, nil versus empty, and signed native int conversion. The reviewer checks reject a changed result for each declaration. The claims cover bounded in-memory inputs. File loading is outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/data-reader/review
```

Previous evidence digest: `b75cc34e737e5cd08b540f98dbe429c8c9333c10aeb9764c2ea2d8490cdc25c2`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The helper converts the raw prefix through the first NUL, retaining malformed bytes before it. Converting the whole input disagreed with two independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 23,040 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `e75bb6a6e0ba561acc1359ca49e0ff2ac0eb7e159907e5565c0ef994846eda54`.
