# Independent review of `cmd/compile/internal/syntax.position_.String`

**Verdict: FAITHFUL**

Evidence SHA-256: `8e950484824e8a7a23c5ba897676cd5a8db391b8eecdd2c05928d4f80feeaf54`

## Independent review, 2026-11-28

The source omits unknown coordinates and uses the unknown marker for an empty filename with no line. Empty-text substitution fails four cases, including a UTF-8 filename.

The pinned same-package Go overlay, independent position oracle and Lean matched 1,800 fixed and 60,000 sampled rows under Go 1.27.0 on darwin/arm64. Seeds were 17, 2718 and 65537. The four reviewer fixtures passed.

The preceding digest was `f4ba3283ba7fcba9347b6f1971c4f6c4c739484139a044d0f294eaf09f684106`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e76ee3778f2cfd789f56f65c12ab1a8e5d4bba3829c5ab2de46cb147b7f021f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `accd25b514695d1f3ed0a2655bb9dac5f551d72938234d3bb673472e3984daa1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `12827c9bafdb340d6e953e9d1e6417647ef4413632bb4e898afa45a0824ba235`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b80493e94729df2b886064f1b368f37ec7c0f01426e431905b43508385b8ee03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `657ac3a0c75739e26016efc9bb169464b844e41e4a71b73e91a193c0ce6a5282`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b4711fd0f21c5a8a89c8ec0051ecd28f5c7e5747441b723a450ac1db4177f17`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8c50b17eddfbf34d4fb744cc82d662541fec9c91f229dae295798063ea8fdf2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c8ceab89360dfa9d6363637ef1415bbf875b7da98fc6b68ace27d7c2dda4f775`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `599f5d24b147b114038c72f5a87a5448d9e182282579d29242efeba7b2db64b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be9f3b1e725ee38bb5366f31d8b0b09237a80a0cf0ee5dbe640f431a77771f4f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f54c7303219d7973439faad377128a986a3310f00b4cb516524cd70f8a35e627`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8245eed3459be28784d454201a8a6ea8257a7b60d741d194ce336495a1908dc`.

Formats the source name and its known coordinates, including the unknown marker. I checked native position saturation, self-referential file bases, nil defaults, and immediate directive anchors. Display uses relative coordinates and adds the absolute bracket when the rendered fields differ. Comparison uses relative filename and the stored physical line and column, so bases with distinct identities can compare equal.

Pinned Go 1.27.0 and compiled Lean agree on 1,800 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise the saturation edge, nil and self-rooted bases, nested directive identities, physical column ordering, and the UTF-8 rendering witness. The reviewer checks reject a changed result for each declaration. The claim covers the declared ordinary in-memory position profiles and coordinates at or after their anchors. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/syntax/position-display/review
```

Evidence SHA-256: `Evidence SHA-256: `742aa72835ef45fa921fd40288d87bd1fbeb7bf08372d26a4cd055e93094caf8``

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
