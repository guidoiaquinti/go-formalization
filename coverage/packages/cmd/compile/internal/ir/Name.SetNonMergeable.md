# Independent review of `cmd/compile/internal/ir.Name.SetNonMergeable`

**Verdict: FAITHFUL**

The setter changes bit 15 while preserving all other stored bits. Dropping bit 14 changes three literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `28887694d5cec3ebc85f3bb3611667f8660eb6443daf29ad243f9d2f774b4f5d`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7dfddc6de868bb55bb8ebc5b147a6f78b3685d7b81e0a270ce1a3dbaf2a1be3e`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `d5092268f10dea836855b48bf708739a5029c7a14e6d0565833e48a002441187`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac1a44c4315660497cf72f23ccfaeb2ae0e75964b6628be122bd84c251ddb5c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35e2a2298f8c266ebb71a25b7b8b7cf870f2bcaf4fa7289c4c14e2e32402c189`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72a02c61873b84971a926c0c98a0c271f47677aa5124116980956661aef5e902`.
