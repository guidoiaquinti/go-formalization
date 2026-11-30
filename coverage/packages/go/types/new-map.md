# Independent review of `go/types.NewMap`

**Verdict: FAITHFUL**

Reviewed author commit `2bb9659` against Go 1.27.0 `src/go/types/map.go`. Each call allocates a fresh identity and stores both interfaces in their original positions, even for unusual keys.

Pinned Go and Lean matched 300 representative profile rows and 60,000 samples using seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The reviewer control detected storing the element in the key field in 4 rows. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/container-types/review` after building `godiff-go-types-container-types`.

Lean uses caller-provided identities to represent identity and reference preservation. The pinned native driver separately checks fresh allocations, typed-nil inputs and receiver behavior.

Evidence SHA-256: `4316a0d6ad57f1b8bc44997aac7d2e3d5d71a984cc8fa1f34d67461870c4a653`

The current Go 1.27.0 darwin/arm64 replay passed 60,300 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 3, 4, 3, 4, 2, 3, 4]. Native checks distinguish a nil interface, a typed nil, a shared input identity and a newly allocated container.

Previous fingerprint `ce240ecbb257a44f23ccb9de841f4ff60c6c5ae05b617de47708ba8734e22fe8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `08c3c23057cd5c644d647428ff3022105147a0075a7153de49c1e359ce3a20c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `198072d458aeda6a17226360a90a7b79ba80fb7963cd885d21739dbf4c3f0853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `255cb9c07d1787b463b2a61f589ddd7030540e7c0fb0ffe46d2a9f5cd167c6ac`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3756b83ce6c305a5efd5d3500ce49bb6a436951877de08c2c01a240284901b34`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e3c63b7b49de6bb6d638d969ee9f9a32bf44b114923a2686868572f4f729dc2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dbb1b833427ac7daa2f8122867d92a0faf08cee4599581f05b1e76bcacf181bf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `535de2bbc83146e75424e685ed8678d1a6848aa6a827d06e5d1602d404d775e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3fe4193af330fdf2d4144d5207ffdf8d449ba813b0d8d86670c1a44149dd2186`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c853fcc1dc98ded8e5f02b6e59fbeb9dcd8a0f79e675041512723b4e169557d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94da952498b98389637d3c32d8a016b6d3628ffa15af688b972cd6bf2d35a355`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64d6cb3b2ac2ebbc17f32c3fd1e090ea823e8a4b3189dd7531207cdc05d39ac3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d6c41f1009bffad026774cc6bf3b88fb1646d4c861c5cbe65b45d1824fe6e0fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff838c82a2dee0960c418f69f4605f71de7b9e8d9e844fd948b915e685e6364d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1651ffe955c1f8acc5fe8e1f8439f5004b3f0df3b7cd9c17605d47a7fe98d469`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c2605ad3d0d79cca1f7516ce8c0041b543f335a1ea8ae5dac9e5b1dd45b5ebe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `893471fea1b06cefbda2fff3c62da51a92087f702193bd2796e0181c87e0458a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `642a779cf0b52a41b8ae0284ea881336212183de3591a46fb7c29f44265da77c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `188b339ea001a1de974453af63b4562b2497dd4a23496ff1e28f42b41b37fce2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32246db7db4dd8564381250cb2db7b65303ad4cac92f3193be3ee272dab098a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb722e1663ae387e997f6aaa62ad00bf7bf830c62ee967fc576685f9aa947926`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f160e4f82803d0eae6b29053822fbf78dc23cb9e208268cb44d4fa579e96f90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `836e78719d62ba320b632db02e7e5c1a2aee60ae16b93b055fbcb4569e9f3367`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2277b49871264745b57b1f3765645ee41db2ad086f69da3e41c8aa42aa8ed62`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9235179f0a2d4a9faa258dbcacc0072871813fa04af97ca8abec64444e4b1024`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a3dae0f6d246f1136d362a4787f83f063d68ea5addb92b7d8b818abe663f84b`.
