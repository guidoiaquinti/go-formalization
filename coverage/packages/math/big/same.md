# Independent review of `math/big.same`

**Verdict: FAITHFUL**

The pinned helper requires identical nonzero visible lengths and matching starting addresses. The control distinguishes identical views from same-start views of different lengths, equal-length views of different starts, and equal-valued views from independent arrays.

Pinned Go 1.27.0 and compiled Lean passed all 8,121 finite fixture configurations on darwin/arm64. The independent control replayed seven literal fixtures and rejected eight altered observations. The native bridge also checks that both backing arrays are unchanged. The scoped kernel audit passed the registered properties. The claim covers valid two-index slices with stable backing capacity, including nil and empty slices. [Independent control](../../../../difftest/math/big/nat-window/review/main.go)

Run the control with `go run ./difftest/math/big/nat-window/review`.

Evidence SHA-256: `c6383b72588a2916a15ec5d7b4216c1da76ac460c62a4bc8d6a52605872fe608`

I independently replayed all 8,121 configurations in the finite slice-window pool in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `f871dfc3ce27bbc2864d953b92eac78b401559ed9c137172a5a4d57c270bfc61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bf5c42ab505e9df668e8367405a0695267957b4e58550524541d85bac40dd06`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3c82be105f1de1268823be80908bc6c8c964eb967c1b53b3f499a265abaf526`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d96f1497ac40b955e123a53731d8e3ca10396e4e5c71b56e89c7a4cbba8c2067`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b18a416043fafeeff86e2e47fd8bb726db3d55758b2b29e427ee686ccc0f700f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `368d41be9f05513ed8b718f39e11c3c130271b9bd88b468769f8d3927ea2324d`.
