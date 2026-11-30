# Independent review of `cmd/compile/internal/ir.Name.AutoTemp`

**Verdict: FAITHFUL**

The getter reads bit 3 and preserves the stored word. Shifting the source word right before reading changes 2 literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `e6015f941d15ee133ecd33bc0c81fa490be4fda54807eaeda923b070ddad327b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `4ab0ca097565376f3e63b7d5c41ad7ad3af44d4fcb0f046aa959253f33812268`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `462a990372e703165c693ffd591207c1135bfde364087855070f206b1c23e206`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab824f38767ab87ff7e7f13260fb8e8be13bb41e9fdf03403065550d30b08e27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ffadceb35e6487d55e7e5fa06530cf05910c9295f27ea41c584c5f743c7efdf9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6233cf86dce2d4dba10ffbcd945b82b7a5df4d086abbd224ec68239746d56e24`.
