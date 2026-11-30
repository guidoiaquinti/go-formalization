# Independent review of `cmd/compile/internal/ir.miniStmt.PtrInit`

**Verdict: FAITHFUL**

The pinned pointers are exactly the addresses of the receiver fields. Reading through the pointer observes the old header and writing replaces it with the new header while preserving the operation tag. Writing the previous header changes all five fixtures.

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean passed 63,480 deterministic cases per declaration and five independently derived literal fixtures. All six registered theorem pairs passed the scoped Lean kernel audit. The temporary fault build failed as described above and the restored driver passed again.

Scope is one valid exclusively accessed receiver, preserving initializer slice metadata. Native verifies the field address and exact backing when capacity is positive. Lean uses an opaque backing token and identifies the field relative to the receiver. Element contents and cross-receiver pointer relations are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/cmd/compile/internal/ir/mini-init/review
```
Evidence SHA-256: `1512ace166464186f565e08c5042be55c5ebd84ecd9dda10729a83016e362169`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `ff245282e8b329ecc635c74a692c30cd66307b17194aea778daffbe895e68434`.

I independently replayed 3,480 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537 in an isolated worktree on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The scoped evidence matches the isolated files. Previous digest `0cff5a64c7645a2a91d3b998c049c5af5a3a23b850fedf8e06f0fcfe4364f807`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c00e75f09b99b03a8c45261d4cc198c4270b083d5d74b0fc857d51171cdac752`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `088933a8c5fea5ce2ef1e5277f8312a154e54bbaa35528d52d22b8a48d6f0ef4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `45001632793fe7be07020320f8a2d67e47b3fdc8022fe467f816a8380eba3bcb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a791d7857c11974d9a70e3e872847d95036a3abc79bf9a8ffd76161cdf53751c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ccb457801b2ea451bfb68920ea3cefed4112c57427ec294afc7a3dbfb2774c02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5523fe4502e46c075eb48b3ea21465b6540634f7ddcb542a8dc166f15b1715cf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a643eac931c9806954fb6ad8b6bea6f92d98eff411af56e34903014f02a2756c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `66da53477274fbb636f282a85b215250e7b4fb26c751e0333685b85090c8ee5a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3461947487fcc8e88779f87ebabc802581d4f2bf294c7fca09db545deed78b8f`.
