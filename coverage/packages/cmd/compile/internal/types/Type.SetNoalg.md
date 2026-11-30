# Independent review of `cmd/compile/internal/types.Type.SetNoalg`

**Verdict: FAITHFUL**

The setter replaces bit 1 and preserves all others. The 0x80 and 0xff fixtures retain the unregistered high bit. Dropping that bit changes two fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed all 512 word and replacement scenarios and four independently derived literal fixtures. The scoped Lean kernel audit passed for all fourteen registered theorem pairs. The restored executable passed after the injected faults.

The model concerns stored bits on a nonnil in-memory receiver. Native also checks preservation of kind. Downstream compiler behavior and caller-maintained invariants are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/type-flags/review
```
Evidence SHA-256: `5547447a0d4e3ff0dc07f9f2a9dd990eb2004443a44c8530320d9060f0aa992b`

A no-op setter fails on the fixed word whose unrelated high bit is set. The four fixed controls matched Go and Lean and rejected fourteen declaration-specific alternatives. The exhaustive 512 finite read and update scenarios per declaration also passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `102f3dcd79363e0ff06b5a72747541e78fe0bfe9c1722332c1bc427c313c313f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `214fec95a786034061b4abe744f7006a0e81b4de86299294bfb612979979c432`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbe3c32f673aaa7b2c63f27a168f91f4a0c66923495e0e85886e150a5ea97dc4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `faa55b20634a08b3451d577e12ed322f13716fd16f9f210c54634c3247388cdc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e04c48fa9a55eb9f498253ddc63ee8a9fffb2d03dd33f5d6a132e500f1cb3e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80100811c9e1fd751737bbcd13257304771db107f1e719d9c959eff5060e37a0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56c892c64f9bb91768ddce099054046aa2ee765dcf89e1580dec86ed14662548`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd09757f703302c4bb1e5841170fbfafc8fd6ba863ed7f1806fe13be6530ff87`.
