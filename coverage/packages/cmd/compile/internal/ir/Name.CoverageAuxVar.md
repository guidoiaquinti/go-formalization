# Independent review of `cmd/compile/internal/ir.Name.CoverageAuxVar`

**Verdict: FAITHFUL**

The getter reads bit 13 and preserves the stored word. Shifting the source word right before reading changes 3 literal fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 131,072 flag-word and update combinations. Four independent literal fixtures checked exact bit observations in native Go and Lean. The scoped Lean kernel audit passed all sixteen registered properties. The restored executable passed after the injected faults.

Scope is stored metadata on a valid nonnil ONAME receiver. Native checks the operation and frame offset remain unchanged. Downstream compiler behavior is outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/name-flags/review
```
Evidence SHA-256: `75ad3f382e5b0491c591cd51fcf4ae887a4a9c94a9451218af091de8f35de22b`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `36e33c29bab0cb7ca0fdb3c1335b1a17e2955c743d9c1a08161a7f8a7b3d3dcb`.

I independently replayed all 131,072 words and replacement combinations in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `53c071ccce851ff15066243c99c85171168da26a9fe910a7a6cbed0d31cc93d9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `216246a8d0346008545d59c151e0fb406c042dd160c00b85e833265e2c5b03f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fc22457eb3a1777623409e4191903ad0405362cd31ddece4bf41115868aa835`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a8fb7cdf26606cbc366117e8e31e94de3ecfb177732545f68ee14315b5a10cf6`.
