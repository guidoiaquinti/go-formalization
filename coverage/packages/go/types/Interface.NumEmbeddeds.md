# Independent review of `go/types.Interface.NumEmbeddeds`

**Verdict: FAITHFUL**

This method counts the original embedded entries, including named, alias and basic types.

Pinned Go 1.27.0 and compiled Lean passed all 17,380 constructed fixture combinations on darwin/arm64. The independent control passed five literal fixtures and rejected nine altered expectations. The scoped kernel audit passed the registered properties. Scope covers directly constructed metadata, valid indices and record-only callbacks within the registered pool. Type-set computation is outside the claim. [Independent control](../../../../difftest/go/types/interface-meta/review/main.go)

Run the control with `go run ./difftest/go/types/interface-meta/review`.

Evidence SHA-256: `5ef9452e42ab6ada806b319b450212e1095829fed4f8092d71b39bae157be953`

## Independent review, 2026-11-28

The count reports both embedded types even when one is not named. The pinned Go 1.27.0 overlay and compiled Lean agreed on all 17,380 registered fixture combinations on darwin/arm64. The enhanced reviewer control passed five literal fixtures and rejected 14 wrong observations.

The preceding digest was `27f4193f587a036913cac08e554754f50bf9df9a96c1df9c84bb7cf94e1e15e3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e699430e3fa1478b9ac70a8b0b68b892a9f8da0d222086ba0311e8609b94543e`.
