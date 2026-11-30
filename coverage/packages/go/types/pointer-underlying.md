# Independent review of `go/types.Pointer.Underlying`

**Verdict: FAITHFUL**

Reviewed author commit `2bb9659` against Go 1.27.0 `src/go/types/pointer.go`. Returns the original pointer wrapped as Type, including a typed nil for a nil receiver.

Pinned Go and Lean matched 300 representative profile rows and 60,000 samples using seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The reviewer control detected returning an untyped nil in 4 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/container-types/review` after building `godiff-go-types-container-types`.

Lean uses caller-provided identities to represent identity and reference preservation. The pinned native driver separately checks fresh allocations, typed-nil inputs and receiver behavior.

Evidence SHA-256: `c642b01538ba2b2068825887335a926e05151b4a94e13b6e1957de4bdd4fc93b`

The current Go 1.27.0 darwin/arm64 replay passed 60,300 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 3, 4, 3, 4, 2, 3, 4]. Native checks distinguish a nil interface, a typed nil, a shared input identity and a newly allocated container.

Previous fingerprint `fa269114aef11ddb6ebd1e3645f3270441fb9b571b8cb1347d7ec259b619aaff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95d3dcb6fcc488761ffec66c291a0d3e7020540d110e0e84372dc90b9cb02c3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5dbe9112baff57d5d83628942183cd5a727ee1ae6ee73e25189581911917685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b08d59606d8cdbc440fcb50749b48e26acc27eb777e2b74d372abfb5f1eb298`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c63ecfd59785126928b1fa21085477ecacebe1e2372e7d073bbb7d6163cba359`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc9d2f34371ac575e24926241955d49b03340b46cc41f61599a90f43ffa2e590`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b142d733863938bf56b9f4ed0f536d31ea78000119b9f977c0d3b9b4c71146dd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbb20f03fd463310d0580549fe189c09f78fbe09183e1c02607ca662a8a26ccb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8a8c8e0338e54926687c3798544f8d36d4ea3cf664e4e08e69b804559b7f916`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e543822ca15f61599bffa1023ce4e784f5f403efe9d970ad26ec7aa717b3d56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d8b5f1fc83d36400e18c72e24b7a7092417d101e78a09574b7634a008bfb3aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05c0e613e723e2ff121eeee8f6e613cf83025fa713a378f8965bd428d03c1865`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f1e5f3957e701f5ef85e2aafb8b591ccdb24ad0825e0851fbb8063ceca1046a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `909145ce4caf95e33454d8b2dda422a0e710c9aa44bc81903c88badf2652c7d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31d1d384ecadb95e900a44460f098a158855676bcb5872166c82c79c6cf2abbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b37624f4bf858f210f62d0f2656a7df50e63b7311ee78002860cd9d7afb56848`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b96b6af289837217be19d313179a60675fa00dec12ad4eaa8a74b1d1e6f212a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6829898c3792c2872c7d66c904ec070428820a032c3c6c64eeb8f177a3242312`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e34dd0591fc7f7b3fd7a1be030a216942ef7a58a544013e9b19ef616b849efc0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `afed8d970e60218d6e1f9c719d146cef6c20be0478f7b00afdb9923465c20e74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5e5ecab1676efdbccf4c28e5697666757fbd1ff1db6e41a3622e8eefd6f2cf7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbaf9a4a0525fff5ee643a276965e341586706860dbfc0a2c7450c154f904215`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8d9c5af308fbe163859d39df95d71adc4f0b9414cb3fe6d1962ce9e223575a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a2b038907f84c2e775da5fafb6b3091c60a9f8de42459464353d1f864003c1fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c13fec75fd4a235c0be89ff7862f519122e39ee7e82b28daf720a52c5c9fd2db`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1fb4581c49b83c3fc65b9ddb8c1169997f48031057c8ee0c00af7af254b4a8a`.
