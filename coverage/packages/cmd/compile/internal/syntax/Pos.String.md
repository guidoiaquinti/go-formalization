# Independent review of `cmd/compile/internal/syntax.Pos.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `4ade0a48ad3807dcabbe886f05ef8c74e715b433a4b446a0a5b12ad4d4bcb3dd`

## Independent review, 2026-11-28

The source combines relative and absolute position triples and renders an absolute bracket suffix only when they differ. Omitting the suffix fails two literal fixtures.

The pinned same-package Go overlay, independent position oracle and Lean matched 1,800 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. The four reviewer fixtures passed.

The preceding digest was `a7f33db3061b0622f84d2a26fdc9113be74c3fdef19631bffb94615605a4d55f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f01ea51aaf75e80f448655cef36e589d3f2beeff72cacdd1719b21ab2e1c8257`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a2f85a60cb558610c9af06f8418b73ce7689780b8a0fa2ccf690090897879b5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `63646e9c76a7ca3fc1ffdd58c35f4de5ef95ccea3f34730a29c40bfda759d996`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `77485340e8cdfe1c78bc42939766fe0924f07fdfe43375e5d5964ab6e2459701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e913863d3895b803d5b31b33ac760e9fc7938fa9a85df5bbe940dde57ccd3159`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f3016d097bbfb3f3dd25a49cbd080eee4c9fb017a77b186a0117183efbfa00f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2c765c30c76ab01a9a58a06271f84b864cf7699a3fa91ede193fc3d5f4461f43`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f454acca6803116dedd1b8a239bb410449aff56f9d476a28b940f362397a090d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `db9492edaeb76f1b779793e569bfc7e6d92a2049a02e3b3daefaf58b9076b108`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ec30f34b08397a30af7cd1525b6153a5ea297c28c96b117b6bcf55c31e114be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60cc4b22f427164c43bb934af8f08d5244bbfb63c10a9b0c9823b20bcaa28ea2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0c074a2867b76c9561dc62a42ed285bf05859c0c84fe295c38d899dbff70fb27`.

Prints the relative position and adds the bracketed absolute position when the position triples differ. I checked native position saturation, self-referential file bases, nil defaults, and immediate directive anchors. Display uses relative coordinates and adds the absolute bracket when the rendered fields differ. Comparison uses relative filename and the stored physical line and column, so bases with distinct identities can compare equal.

Pinned Go 1.27.0 and compiled Lean agree on 1,800 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise the saturation edge, nil and self-rooted bases, nested directive identities, physical column ordering, and the UTF-8 rendering witness. The reviewer checks reject a changed result for each declaration. The claim covers the declared ordinary in-memory position profiles and coordinates at or after their anchors. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/position-display/review
```

Evidence SHA-256: `Evidence SHA-256: `a3bdfc936e71f5eca0115a5bbb29d360666bd7752d17d70b9d197a37d89421b8``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
