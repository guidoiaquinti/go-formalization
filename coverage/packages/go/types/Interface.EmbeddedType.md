# Independent review of `go/types.Interface.EmbeddedType`

**Verdict: FAITHFUL**

The indexed method retains the original stored type identity. The control distinguishes the alias pointer from the named target.

Pinned Go 1.27.0 and compiled Lean passed all 17,380 constructed fixture combinations on darwin/arm64. The independent control passed five literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope covers directly constructed metadata, valid indices and record-only callbacks within the registered pool. Type-set computation is outside the claim. [Independent control](../../../../difftest/go/types/interface-meta/review/main.go)

Run the control with `go run ./difftest/go/types/interface-meta/review`.

Evidence SHA-256: `84a423989719937418983e6742af6e7c6d6942db04da9d672f3ddcf78789ec58`

## Independent review, 2026-11-28

Positional embedded-type selection preserves the actual identity, even for an unnamed type. The pinned Go 1.27.0 overlay and compiled Lean agreed on all 17,380 registered fixture combinations on darwin/arm64. The enhanced reviewer control passed five literal fixtures and rejected 14 wrong observations.

The preceding digest was `8dc984789dd370292f6e0fbd14e0af3cfb14abbf792fcac43442815924274c88`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `724b8d19ca05f5060a066f06e1cd0743a34acb86c7777b2748d82bf1fb1fbc5d`.
