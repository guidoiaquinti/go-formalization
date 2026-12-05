# Independent review of `time.Time.AppendFormat`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LayoutRender.lean) · [Comparison](../../../difftest/time/layout-render/check.go)

Evidence SHA-256: `69d8a9d0036d729736768abfa35499547edf26f1789b9d9b66862307f2d1c144`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52b13aa44d2238fd043477f6f96cd86140b692508a1539930e4393a86ff36e57`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d58fe32fc84945ca7222de16bdbcadd2aed2721e9c63d1ae8757f2703d9cb958`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d38f58d6cfa05e11c013bdfa9ea69a9acfee6418f1c404b36e567e2cd313b0b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c883817abbde88ed314433d091c9f8d083e2ec4c3eceac77df4e759ce9e9de1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7be367c374364c27293ade7396447c2592a7dbb579942471404171a3932be28e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c69f8294c70838f156f53650959ea1affa8afd5af6a6c6c301c5cb6b4093550c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a04f1cd779ec7c6e897c980c6972ded83ef185ae2dff6ca3d2a8778aa1ed192e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ed5eef98d30d9ee44e80ed550328e45aa3ccb3141a09c8e6cbded20941daab1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c6086945d40d4fa61be5f0c8639f3db109fc46996cf799ea35e2dcfef8c7ff7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37d6c18336727b79763588c2f6f60c63e1fc249457160afb149f74253561a2de`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e4186740ff63e09d9921cf84b7bbfd4bcbaab2c1d5c89f55a6a77a060eb0584`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b26272bacb14be12da77744f6cd6462be47b67aeb8ace06b0c69f91c0183454`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `418ad3bb2aae0966c73c317873975012c4f6c9b94a29d6eb102c5d15903f9c44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd08e0724c9e22c2efae6b1892a27fa67967b8778548d4a5c63be3b34e55a810`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `24fce392f119b7364c0bf3c93a33b26b71c7bf4cedaabcb8bd57959b99b24643`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c04db64aa377bd839bffe779ab373909366fe195780af3d822c9169c4dd6fbc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `637b1f1c80dab37ac61f98905640396915808e4ca84357f47a6dd0c7b570950d`.

Pinned source and model dispatch on exact equality with the RFC3339 and RFC3339Nano layouts. Native differential evidence compares visible bytes including precision and literal differences. The internal call is established by source inspection.

I inspected Go 1.27.0's pinned `src/time/format.go` and replayed `go run ./difftest/time/layout-render` on darwin/arm64. Pinned Go and Lean agreed on 5,160 fixed and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/layout-render/review` checks ten independently specified observations and rejects six mutants across the batch. The sampled layouts use individual token templates and concatenations of at most seven templates, with independent controls for a long digit run, raw literals, and exact RFC layouts. The control checks native fixed offsets at both endpoints -86401 and 86401 and a negative sub-minute offset. Allocation and arbitrary zone lookup are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The source selects a fast encoder for the two exact RFC 3339 layouts and otherwise uses the general renderer. Native fixtures compare exact output and retained visible prefix. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 5,160 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `2a730dd221dbb6d09d46f03650206b99dbf827354abddeac44bb9af5a3b0fc3c`.
