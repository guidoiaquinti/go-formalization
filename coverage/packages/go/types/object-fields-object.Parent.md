# Independent review of `go/types.object.Parent`

**Verdict: FAITHFUL**

Evidence SHA-256: `6877bb87d00786b307eda736ad34ffae31204eedac1ebb0ec492157ee0ba466d`

The current Go 1.27.0 darwin/arm64 replay passed 61,080 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 4, 4, 4, 3, 4, 2, 2, 3, 2]. The direct overlay checks the exact fields, preservation after setters, and assertion order for zero object order.

Previous fingerprint `ea355b5c9d6f9130960691b9a4dbb90ce070e08f93a35e6b7ddda54d554729d7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95ed3d59b52e38f4cf685d2e1da4b8edc2c2ec3beb35cf73fa2ca21bd47181ff`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `898cb51f8c5accf7d18560faa7c243633116bb5ce251bf1e2cf34ae16a6130a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec9342a788300f587f177ab8db5a00db0fc159f10e8509d590a9a88e64d8b01d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00afe2784d453c299b9e95c646222e2c3c2e4c872013354a742ff146dcd5eb05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `148a0692c363f0995ee83d910f976087a356a602b073a9d6d81a025719fd7d75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3776db88082a7747961a3ea75df19d86608adbf9479e4163085147d916ae7033`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd5465bc34f9d82e151dcb7c11c9103969add914c3d446c46221414c29523e84`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4577e3bcc098d4bd2e9226b6e4de42e6be7779fdb6a1cd2cbac0751e4e17a6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `537b8b4af9ae16b3bd05a1d2842a259cff64016c75591b96c238611b3bab8753`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa45a1333c8ace4b6e97915d6288aa91974962edfb356eee65aeb19e7325dfe9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cf7bc204cd8e00343527d804e6ea63fdf33d4c49cde264ae2cc883612db907a7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84754214b999ef61c1533a72b9f648f7ebef62917627ad4e9cd5708f3c4e6261`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `973d16e6465abb29a0c8e4061b43505d70a2f997ade2cf82011a1ed833b770a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5343af917fed96405bb5a18968afda2fe9b658be674fc3135cb18ac8f6eb7ba1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `deba1aadd55444f25361d5ead921b20389e3a44e948559e2e797b9d088e3d77a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dcb65993c8e7e097fe945a8ae701de120c926480869a86e2d772eff0498dfa7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5ca9494ffb85efcd3b39863f2de445bfc6903bc8cab9e0442feb629e22aa8d9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `81cd0a4369faa9286d3af7e6d2af29cfc28fbf2f20c7b9cd154aebd5fedb9238`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7af7454b9755a51a44844abb5a52900ba634ebec66fae9b66d7f21aba4a4ac9d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bbec2ad55401a7d96fa42e149c0cfad9b10764b558abc927c17edbcdb455a74d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3017967d95defbd869eb54a8239164f8906481b97eedfd55a27d31ebb314047`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ff5f4380db5a7300fb1e9e13a1741e05928c0079e0b8c4352d1e7267dfa16272`.

Distinct scope pointers with identical labels distinguish exact pointer identity from equality by name.

I reviewed Go 1.27.0's pinned `src/go/types/object.go` and replayed `go run ./difftest/go/types/object-fields` on darwin/arm64. The pinned Go and Lean comparison passed 1,080 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-fields/review` checks four fixed Go and Lean rows with literal expected outcomes. The mutant for this declaration fails 4 of them. Lean represents pointer and interface identities as tokens. The evidence covers native word positions and full-width orders, with assertion source locations and concurrent state changes outside scope.
