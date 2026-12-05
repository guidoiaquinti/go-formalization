# Independent review of `slices.partialInsertionSortCmpFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/PartialInsertion.lean) · [Comparison](../../../difftest/slices/partial-insertion/check.go)

Evidence SHA-256: `da6ef488daba9822cf4de080b6d3c1671baaaf9746657480f4d4c95575ef24b8`

## Independent review, 2026-11-28

The control rejects rolling back a completed swap on comparator panic. The trace and backing checks distinguish this from the pinned incremental repair. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `aab6da99085688ace17bab96694ef909521fb3f5e69f2a82eb847f566c472284`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `231d4be5533864475c8a6744ebd3c8815c38dcc9d44a8e1384c411ef76478347`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa72b4387858df9ae4ad4eed0db4fb684ccb49e5f82128f95809d89e63c5c412`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e114796888f9948a8b0169873b68f8896f6e63ad55640d228367870795ce14a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `82e58c0bac8bb6bccc4e285cac6e79e5c94cb63a0ac3efd84446debd42ed59f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffbab3c5046472b516493adefa4c261c46735f3887d85e1cfb673082553242f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9cc6d68bb8a6997fe701eb75c533a01972471dba356226819af0ea4edfdfc448`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d4b95f70874efee8588b4529c200889b461fa193bdca40729fac5f6c8f21628`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `41ecd8b28c6b17b96d7eeb67dddfe424acd02a7db496b8898c0c9215c6850ad5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50a44d85d08ad9fd2a49f699fb634182822686552ceee2c1f9e2aba17c5dc15d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0058713ca2b0c15a2da0ae3dde8877315f508702d06021c656d355da8f83450`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `94f8ba203c91c293d1ece22d6f108d2dc6394aad1f0b4819d378a6320f76ebbc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d506637c125be7c937faa42b416ed2b11654ca425631febdc3abb74fd9b6fd99`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64df5f2063cad1a2678e52e56af89fdd629a50d8fc5df9e9c006187f75e4885e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d7bb681fbacd45ce710b177b2f8e3f915dd7c9da8ed7c86779dada6c5e2d000e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81f807c38adbb64d80352c7fb156eea03a0a7144d482b6c7ec915a59cee372ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5559195962bc9a5d5b22bad88f956507787c6d8688407f1e98a2268d24448388`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `728f30a6d26c8f2d012c0af9f811d42b7493dd4d1a00868af209d314eeb1393e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `037f057c3487862f89ea5ee0f5ded4a73f365128673c112fea0868a6e2570a07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e3ce47a8e53e5ddd2f87968e7b30263b19c153265e30319f92bbe164045bbec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73b5af8d5a76a4f7730ba017c2892d26fef51426ee22c0983caac4a9a3dcd1e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `252d62561d25254e9a5675c81911b7bef76c035bcba494af0e1c505a5f92be73`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e002f93558eb9a398010c9edb1964bcbd8e2f855ca1799dac03666b368b2d7f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `49ed8a77d1eb5f883c5c12f9e5d43087885ea7f7bfdda204bca10652c5a47e3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `910e5bf4fd6c3a7d57e682b18b7c84e4729cdbcd458f87d58436c8f96b56647e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc08d42e9f3732ceb299c53ac2e3bb6589e2c615510019ade4369cf63eaea0bb`.

I checked evidence commit `d3db135` against the private Go 1.27.0 helper. It searches from `a + 1` and returns true when that scan reaches `b`. An empty interval returns false and a singleton returns true without consulting the comparator. On finding an inversion, only lengths at least fifty can repair it. A repair swaps the pair and shifts left and right. The left loop runs through index one, so it can modify index zero even with a positive range start. Reaching the five-repair limit returns false. Comparator failure preserves the observed callback prefix and completed swaps.

My `go run ./difftest/slices/partial-insertion` replay passed 25,742 boundaries and 20,000 cases each from seeds 17, 2718 and 65537 against pinned native Go and compiled Lean. Six independent literal fixtures passed with `go run ./difftest/slices/partial-insertion/review`. They reject shifting a length-49 inversion, clamping the left shift at the range start, rolling back an exchange on panic, and allowing a sixth repair. The prefix fixture uses start index two and moves the smallest value all the way to index zero on success. The panic while shifting left leaves that value at index one and preserves the comparison leading to the panic. [Independent control](../../../difftest/slices/partial-insertion/review/main.go)

The scope covers valid int64 ranges and fixed, non-mutating callback scripts. The boolean is the helper's own return flag, including executions with unconstrained prefixes. Arbitrary callback mutation, invalid bounds and concurrency are outside scope.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
