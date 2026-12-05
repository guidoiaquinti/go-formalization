# Independent review of `internal/strconv.float32frombits`

**Verdict: FAITHFUL**

Reviewed author commit `2606a78` against pinned Go 1.27.0. The noinline path preserves the signaling payload at binary32 width.

Pinned Go and Lean matched 2,880 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Five independent cases rejected seven incorrect results. The check exercised the private Go functions through a same-package overlay, using noinline wrappers for the raw conversions.

Run the [reviewer control](../../../../difftest/internal/strconv/float-deps/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/internal/strconv/float-deps/review`.

## Pinned replay

The registered comparison and independent control passed on the current tree with Go 1.27.0 darwin/arm64. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Internal/Strconv/FloatDeps.lean) · [Comparison](../../../../difftest/internal/strconv/float-deps/check.go)

Evidence SHA-256: `9688b212f083569bdb3106c115938a748317824ba25a37b53507708234969507`

## Independent review, 2026-11-28

The noinline raw conversion and direct math bit oracle detect altered binary32 payloads, including NaN payloads. The differential compared 2,880 fixed and 60,000 sampled rows. The registered differential and reviewer control passed with Go 1.27.0 on darwin/arm64. The preceding digest was `29214e3ccb7eab590435bb07a467f8430f6033e2a1e3bff949d0f471d820723c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c5dd04d1fc016c9d31da821e055fd38b8857ce7a518c194a5b6efcb179e4e51d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d2f2cd2ec004e42b3250d360032b92fac110fc844cf4c028c272ff3b43abf438`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6cda47385c7ee7fca00481d574e0e282d4052bb82b74ee3f89c04b62d3fb2707`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `291ef2d51bdbac24f9266b4779cc9a0dff0f6eb9261e83b14f89ee71265c5a3d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `235658807e3c764f61f2c1e608f9147a523de08553052fb60b5938158ff416e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `98533b1b184fd313a121381f1ac00e171c6056dc6fa492165a5db2bddb4f0768`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b25b04cd59d4b148a7e92ad1bd852b5a95f3e34f02aa84d91bd5c3f3cfdde22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f2e2d58191f0c9a10213e49ceeb88e38c9d9b64e975161a5b34986148d14d3c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a5fc5436fb9e6e5120c7543f855c85817d6aeb6db1284008e73a66915f717ef`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b972300dd1eb0442faa0aa1dd9805b50ef0de5c2c5fccec624c39013002e4b67`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b30efd24df00697e674ed22ba88d3b4db1e64fc42f21cabdb2fb2611fb11f92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8f0016b8b25b14d1855faa62e983606bd1703b0a66386ed9201f739a86ab2a5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aae14f3b5e1e231a24fead9e39ce6729c7d314dc6dc2b33b827bcb79122b8ba4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d5afee60e3aa4fe3dd53b3083c11c3b76f09f66bef2766668ec2d019e289a863`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad0422216479b90147e5ec17d8b70ea00f2f4e449d5df0e7891e1bf9b3002b4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a84d529c8a7bcfc912d3babfcae349a4af96f7d37ce8585c1aa375ac09b47397`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `658463d6e371d31d3bcc76754227fb1d020ce4a175f02b42108b820884e5bb8e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b0df6ef151b7f08e04f9303b3c9fcbe9193bad2929fbfee0b16b07c8ba35769f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0dcf40243d2383536fec5df552b7b01b36dda001293755554d6688d45ef48af8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06822b0d2e1f8d4e2f4513355885be49a984263e72af5fa1a33fe01214d15338`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2daf9d6379bc159007406484bec2e9ca7f86a68ceabf524f95b40b216e6ead3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fc55517cd7d1fbf2409f5ad5466321f45a22a660f958d8d1bc1e107d940efb00`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
