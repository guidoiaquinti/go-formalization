# Independent review of `cmd/compile/internal/types.Type.Recv`

**Verdict: FAITHFUL**

The receiver projection preserves exact field identity when present and returns nil otherwise. Returning the first regular parameter changes three results.

All 5,476 exhaustive cases in the bounded signature layout product passed against pinned Go 1.27.0 on darwin/arm64 and compiled Lean. The scoped Lean kernel audit passed for all thirteen registered theorem pairs. The reviewer control passed five independently derived literal fixtures against the pinned package and Lean, including checks for exact individual field pointers, slice order, nonnil slices, capacity, and shared backing when capacity is positive. A temporary build injected one fault per output, and the restored executable passed again.

Scope is initialized NewSignature metadata, at most one receiver, zero through eight parameters and results, and valid indices. Native checks observe field addresses and backing directly. Lean represents opaque field IDs and logical slice capacity. Empty sections skip indexed calls.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/types/signature-meta/review
```
Evidence SHA-256: `fe5549296c722b13ecd564f44a8d7f18536a1d015af01883dcb325ee0ffa7c5b`

The fixed controls now reject a separate incorrect slice, count, flag or identity observation for each of thirteen declarations. All five fixed controls and 5,476 exhaustive signature scenarios passed. The native replay used Go 1.27.0 on darwin/arm64.

Previous fingerprint `6656e021f1f53fdb7c46d04fa0136c9df62f6ef64cca3b108c4e4b065ef13d0d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `645dbb20efe759d04154149d29656da19c712bd74d0fb513ee2bb41b6f56489b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d3ac090f2b201d14c95de49a25eb9accf12b831145080373b183c6064ae8ee71`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ae42b3116234f71545f60c7a941b168e50410880c58e0569de6c97f9828eaa82`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `843cdd4a0afeea31915bd886d01b555dbd6a192bd2cd26e7fc84a163aac57a2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `801ca0bec583ed09419cadbb9c9d1af6cde1b32585328e95e5cdb30a12fb39e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `091307717e5d53856fff465869fe9a064b23b22a843da10b23d1f4bfe98ce226`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b08da77013a0d4feb95d28609c5cf6dbdff57923d81209246f9067200041078`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `249bf748a35c15be488221f26a276de284e076e1fa2bcb13fef832c224f99ff3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c0615e52dfa4a9ff3f2c4f919467677bfb972dba34d6c6715ca8c7decd3b6e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1da278014d625420bb09682a6e4679db778edf1f4042066576e41097785b0abf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d903b15ebd83ab30d96d52b78fb70728dd40879a1a8fef0655541723e17fca3b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e504a58fccb8da2345172df133f88d39100230238c7942d6a9f071b6f9c8f03`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c867e1dab174dfa0ae919123eb29280f58fee962746433fc63fec998552500f`.
