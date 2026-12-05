# Independent review of `time.FixedZone`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/FixedZone.lean) · [Comparison](../../../difftest/time/fixed-zone/check.go)

Evidence SHA-256: `4b0d9de6ba2252593855ceadf0f1ed0e422682d271bbe84e565de62b483e48cb`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3df03c6bc354bd53f502b280ec409544042b52f47d334f01ccde8d0b197095ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca13e77250f49b57960fb2f9a7c9d255b1f0faeee408cc69fb69c13a095893c2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `760b325ae678ca6ebb90c70123aa7847ac8224876025c7c182e5a0b38f601727`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d5949db88f24697917a3f458eece083f8ac9dbc034193a2395a9e0b19fdca5f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a921ef6fe75c1aa0569df9a7a06491ade4a4ae687811eae7254f32b418fbbd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ba64a8aa640a937052dbd34b807a9fab8574c6216cc7ef873c4396314295382`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `352edf9d00156d88996c74efe8848001020394c9082c6da04264a086382ae26c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `34a98f8f107b48ad5caac567f9e5dedc50eaa97d9ae29f90274265d508c7d1f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4838798eb732e8a59a118c47acea401b9ea822a231847784f89d7fd0ecb0db6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `21ca9fad39d71fa911c33dd223cc3babdea48d3e71a39f5420926c02f1b28af0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8a283ba39ccd3a2529179acc4374ca3231708c7d6b5361c990015847b828df39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15e083003b3cecd257b475e109f98032057df7701826c4295f10cddf3ce35616`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e617a789e46172b31ce4cabad4ae75c368b20c563903a9968ddc4efae71aed5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `494312c086c65dbf3b8d6a2581e4dcd77fa8c6aea001dfa7b6d5148c36ba0d5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cba1ffeb7f7b1f66f746a6904ccf60396198e0762b7d4069ed011f5f7580e02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7a42296ccc836a755bff0c896d67ad7e3acc8d83b1af40f825889b76d897f70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `023d6f2f38062d8209f3ba41465cab03b31380bc75bee61c69cfa993f019b770`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0727538f846a65a4aeb51607c05ba22951f897e5e35dc0680c5894b8903a23f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63b721e546b0391901945a6cca3d810b3ad67e7effebdf67a98405c2890f4390`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ac7b260be9aade6571fcd6934ecdb2a1d0fa24bf1aaa4aae235b64514973f90`.

Returns a fixed-offset location and reuses location identity for unnamed offsets at the supported whole hours. The pinned source reuses an unnamed location only at integral hour offsets from -12 to +14 inclusive. The private constructor allocates a location with one zone, a transition at the minimum signed timestamp, and a cache pointing to that zone. Native checks also observe lookup at both timestamp sentinels.

Pinned Go 1.27.0 and compiled Lean agree on 741 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise cache endpoints, fractional-hour misses, and a raw non-UTF-8 name with an embedded NUL. The reviewer checks reject a changed result for each declaration. The claim covers state and repeated-call identity through the native checks. Synchronization scheduling is outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/fixed-zone/review
```

Previous evidence digest: `efeccd27cab564ddb4f6596e5f86696bd923c97fe6a7856e9138b01ba86a7363`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The public constructor reuses a location only for unnamed whole hours from minus twelve through plus fourteen. The native fixture directly checks reuse and distinguishes extending caching beyond the allowed hours. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 741 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `4098eb42fa99acd7e04f248f41a11ed4c9794216b4568553dea90432d0413fbe`.
