# Independent review of `cmd/compile/internal/base.isnumber`

**Verdict: FAITHFUL**

Evidence SHA-256: `28fb97bd0220760d6848262a85e1034ceea8f2191ceb0f9b9d6867e95e346946`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ad6fcb267c0af20d21a46198d4d322aa07505a3d3a7b30772ff878c7635b218d`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2ab30427ffe25a6facf3323c4222513fd5643658a5d3750a0d6c3c042df5d133`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `616c42b791c71f6a708ed96d71bb3627a67242322756c2e76ddd39fb64fcfa1b`.

I checked the runtime float, timer callback, ZIP record and method-set additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `bde295f7ac81820d3182fd04bd276eaa804309a5d2061a89e7b73a48e3659575`.

I checked the Selection additions and the runtime float proof rewrite against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `faa71808a37cae270afe0181ebd882acf326e2e7ca5bcecb2c87aacabfb01d37`.

I checked the ZIP codec, timer, runtime float and go/types error-view additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f98ce1922075f2dcfbe33dfffc89de7bcb0ca0802d3f9c200e42476e08bbf6cd`.

I checked the runtime alignment, ZIP directory and timer additions and the go/types control changes against this declaration’s evidence. Its scoped model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `261450c09a40c669accb282388ebcd74753f01a7ae864b52d8faf558d4b1cfed`.

I checked the ZIP buffer, JSON flag, runtime random and compiler syntax additions against this declaration’s scoped evidence. The model, Go differential and reviewer control are unchanged. The recorded results still apply. Previous digest `8eda931d0612e1c3581fefc8511fd13a351b5d902a4d76e486672dcfa9aa8b2e`.

I checked the Zipf and ziggurat additions against this declaration’s evidence. Its scoped model, differential and reviewer control are unchanged, and the recorded results still apply. Previous digest `d69435071fd0d2f8cd1036b7743fa2227c2f5f97b997c9400437dd9152758d69`.

I checked the shared additions for constant binary operators and the syntax control changes. This declaration’s scoped model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `6e00d3be212b1f8fb11a72fe016bff78f175dd40da5fbdd63a854d2bde9d16f2`.

I compared the constant parsing and formatting additions and the ChaCha8 framing and decoding additions with this declaration’s evidence. Its Lean model, Go comparison and reviewer control are unchanged. The recorded results still apply. Previous digest `ed15b0e2247c601944baa17f934e1f8b3bf29523c521096eec35f28b9fa708d3`.

I compared the shared changes for constant float observers and the final slice controls with this declaration’s scoped evidence. The model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `0d9ea0b99e33f8e7c9be9dc218f76edc51433567498877f73a1bf7fd05d0294b`.

I checked the shared changes against this declaration’s scoped evidence. The additions cover compiler expression flags and constant promotion, and the control changes cover URL and slice helpers. This declaration’s model, differential driver and reviewer control are unchanged. The recorded results still apply. Previous digest `9185aa46b600c2d12abe140edec28782ac3fe8c4331ccda35e0c907f2526e09b`.

Each leading rune at most ASCII space is encoded as a single byte. Every other decoded non-ASCII rune or malformed-byte replacement rejects the prefix, so the Lean byte loop preserves the decision. The control distinguishes recognizing a sign from requiring a full number.

Pinned Go 1.27.0 and Lean matched the independent oracle on 5,184 fixed inputs and 60,000 sampled inputs using seeds 17, 2718 and 65537 on darwin/arm64. The shared reviewer control passed five fixed cases and rejected six mutants.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6b6ea7b6e085f38a69733bb4f40cc7a22c58953db298ea95c73f5b1573c6045`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27db7e634a4e5da3c1f0df4c076201222c0cf97ea84ef3960244bff798dd8bfd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6dc700eccdac80b40d81fdbc1a398166df5ca832baa5d582482c7dc69aafaae8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `88f3f3bdaf021a48dfb7c00c8a6b723ec5dca327e32a3a161ad89851d2f6a812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1348fb83c622184c3890bc092b038dd63a4c4068b8a3fa9d5183957d323f5d87`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f812c3a6deffc6f880add8dda69314980fc1eaed0c793268527101820d1a995b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f857bcacde5ff80f5994320759ed484e5921b70abd30756edca133d3ff67d9a6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6ddf195939b318b531965d86ca49b30096257939c485c666f9ed2711eb0c7102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9b641a45729429aee84124d1942c851b9967a4e1ef2628ff0dad06440935a8d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f803295821f1541b491e037ba707ed47aa6af8dcddd66003c7a47d2afba5204b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `744c656ef23188047cb38164e8ab352f3afb21f710b57d746194fc8aa7af4d2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9843ac03c90dee0053ae1884ac9faad0427d9cadd58be768de220e085554e547`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `00a364952d683d0da337fe7cd6df7b34517b97e1f86616f68219647796a877b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `067005e85a01403f304fcda2e1a0f3e9a6460fe5f3b82de23c3e132a3c509c07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9dd5629cafe3df33cdcf85d7582a1734864aa966c192697c3d5600f68d0162e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f66f36c7b6704b714ee5c2791adcdd434217b0dea033cd192f887268975c8b42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7750d2f37f4d7329e3a0acec77ca67d7fc2e5362e50c5984051e2c5ed2967cdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fee7b263f7950c57b87355e9915521c98c510a2a44099ca1bcf72887f367415d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cb9abe9007c782ad1a864a6cc23853c48ff94d0070573f4f6e49128953dc837`.

The prefix detector skips leading ASCII control values and space. A sign qualifies by itself, while a malformed or non-ASCII leading rune rejects the prefix.

I inspected Go 1.27.0's pinned `src/cmd/compile/internal/base/print.go` and `timings.go` and replayed `go run ./difftest/cmd/compile/internal/base/diagnostic-utils` on darwin/arm64. Native Go, independent expectations and Lean agreed on 5,184 fixed and 60,000 sampled cases using seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/cmd/compile/internal/base/diagnostic-utils/review` checks five fixed observations and rejects one output mutant per declaration. This evidence covers raw label bytes and ordinary registered diagnostic positions with valid slice indices.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
