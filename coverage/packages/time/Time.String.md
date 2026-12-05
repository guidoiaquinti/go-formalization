# Independent review of `time.Time.String`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DebugStrings.lean) · [Comparison](../../../difftest/time/debug-strings/check.go)

Evidence SHA-256: `6add8839ca1a795d94a3a534799763c7da9591a2d9b5db5584374553ce0bbe70`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `14aa6416fc4236318dfe05412a0236ee67244e29489efc3bb7f629dca2147cbb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `283477436a87bcbc1adeb0a24702524a7c251ada494c8c3b0de4a13892560f71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc9627e02089db6736f71cd1262b87188dcd1af397de26be482b34ef1a9d2977`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50250777f3ea4f1e4a107b498dbac6b758430ba77c32a8814cce1765c51ef3c1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13754385ea7fc4564174a241560afb28cb760e2a5ad608446711ad4b56f30daf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4557998f51a6eabe7830a4b436eacfa2b58c8ef371b9d5def93c022eeaf95c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f611475a623d7292d37d62f0008aadc1f90651cd10b34de1c20594c943be7f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c2d2fdc1d30c4e63b18ef48705b09e3d0d64bf438346f6de689c61b04aa7a95`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70b87a1c966242805e5810669980aa4ace99687f0a95702f357771e55d80b1c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ed164a69adc7acaba653008f610eab1d24a77677676704ca36debc5f11e1ec2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ac3468439c9a6b5394bc4177704c46a1b0f8515dd7a718efd3cafb01858a2f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `52f3343037b02cad1b0dfb160c7b3f636e6eb46dfdf9f0666c2de7c09916355e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9af65daa994d7906262ffed0e3caeb83e31cbc8095937b2b62e42e1fbc4df1ed`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `716355b83d98dfe1b2dcfb077a95cd8ee2cb41a72f8b56f8c4d21e28c84365f5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `323a6cffb7cc1a612b07a6dd56132ba0da34da62bd6981b4bd61516aa2800766`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12235ceae5d17e6216b687d4edf99c6d6e6ab1c575beeebb257d3ae7ce730af7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dcd18883d2ce869c13203ea7b7e48340ce2ea4238bde3fb9a677d824ef2b93d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `497c6aa5d0191929076b9df678fceb8af637be6867ce00406f6ecac27c6c8e69`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f44d25214bfabc5a6b25e4a9d869f302054167c5e7db60f83758c9b7fb10bda7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e03907d40cf174e63493714fca01177f7eb2549acde21986620a9215d60d6057`.

The default calendar and clock output keeps the raw zone name or repeats the numeric offset when the zone name is empty. The controls exercise fractional truncation, offset sign after minute division, and the exact signed MinInt64 and positive monotonic suffixes.

I inspected pinned Go 1.27.0's `src/time/format.go` and replayed `go run ./difftest/time/debug-strings` on darwin/arm64. Pinned native Go and Lean agreed on 2,940 fixed and 60,000 sampled rows using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/time/debug-strings/review` checks seven independent literal observations and rejects five output mutants across the batch. The evidence covers valid stored nanoseconds, resolved fixed zones and deterministic native Local identity. Arbitrary layouts and environment-dependent location initialization are outside scope.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The debug formatter emits local text and adds the signed decimal monotonic suffix only when marked. Independent controls exercise the minimum signed reading and formatting without a monotonic marker. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 2,940 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `61bfcb9fd4c221deae4e3e480350149f96a1267309f34ded77fd981e5138c64d`.
