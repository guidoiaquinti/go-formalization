# Independent review of `time.Time.UnixMicro`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/EpochUnits.lean) · [Comparison](../../../difftest/time/epoch-units/check.go)

Evidence SHA-256: `f8565122605c554608951aff465e50c5a779707770aaa0b01e121525e22172d0`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ae32cb3fa050f6358c7adcf33d6ff54b17597bc8350569637fe05bee861a72a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `292cdc6f45cfcffe063e1315bf8ea31350123699d054c17527567cd2640000b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6302defad3279ad2451e6551f9df48c65aa907bf9fe32aef8f607fe347c5f095`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e76e82a8169e174bfd7df2665211d52c9eb60f02a769153aa080c2da9c4dd274`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0b151936dd1847f38d9741a6e9c5282f993cf1f053c962927b781ccaf435b2de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2e8eb5bd5efaa75361669e797333641c77b193858477f05049e62cb33a4225fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a500c5c780c73eed543dc70d161f2e45e596277095bf01b02f1eaea3610fc50e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15ec852d2e0b25fccbddca46d9c843807937c54d76e886b1895086afb07df82d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcc3acf3353fdc2a1f876631782b154bd22bf9f5cf326d690352dd65f3bbee79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aadb16b2fff4a4c3f3dfb3fdbd72356f4e3e967ef7615e93b69022280ffc2e4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73ea4bacdbf22b72f2b4c5fa865ad8ba2f414a973e0106354f2c396073b0a20d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `40ace6fdcc351119e0f53da91aea1490052172a7b83eee1fae777c6b4fa0dc05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c23caf611f753270b01cd929eededc3df75438fcbe451bc3ba672c13b656cf4e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eef7b43bb3bfc6a154e9ab4a9c0415c13ed7367ec051f4c3e906b06d5ca80dcc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b5106c8849bf7befd3157fbea96e1b8417f451785021296c03e326d10d99c1fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2acc5548408ef8c1ce13663b6c27e1a54ab1131a087a0d34487e1250ade3c149`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e825d7a222decb44140f6e782ff5b83f36a7222c66360dcd0af4b3af16c5011`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fd642c8f6d54ff90970eb0871b7ea0099e57686e3d1cf7cfc8e84219e92128f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1671046b5717774004f5c9df3ea514bea093e0d9d9053153d3b2e110aaa14890`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5bd5b7fe4ba06399264c407ae31379a329d8f98a7d8b6e9da70e065bbf54bd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d060f838573afd34e439fe95737efb0326cb8420b76759fc6c66baa792c67e9f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f2a7761a36685358d6b97545159700728ebe908ff869ae3b4ac230f268cb9d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d493dd0c1be058f5e90af074205829bd465f88b92db415a50e746d382ee7c125`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5362dd8acb0df105fcf88ed48ab80d09044e80d3e352797c7d063dabc48603c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b043d4e443c93a8b8b757433f2ad46b96c33bfd6ba0da2d322fc5a914ae13c33`.

I reviewed evidence commit `ff84bc7` against pinned Go 1.27.0 `src/time/time.go`. Pinned Go decodes the second and nanosecond words, multiplies seconds by 1,000,000 and divides the fractional contribution by 1,000. Fixed pre-epoch and high-second cases distinguish rounding and signed word overflow.

Pinned Go and Lean agreed on 2,560 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64 via `go run ./difftest/time/epoch-units`. Five independent native and Lean rows passed with `go run ./difftest/time/epoch-units/review` and detected eleven wrong outcomes across the group. The scoped kernel audit passed. Raw words outside public representable ranges describe the pinned implementation. Lean tracks time words and native comparison observes the exact Local location pointer. [Independent control](../../../difftest/time/epoch-units/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method scales wrapped Unix seconds and divides the nanosecond field by 1,000. The negative epoch boundary remains negative after the componentwise calculation. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,560 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `85d7ce4afb007d96c9557a405d0b3e69083009ab48f7ee800721b191d706b80a`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
