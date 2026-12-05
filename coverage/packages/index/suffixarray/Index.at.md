# Independent review of `index/suffixarray.Index.at`

**Verdict: FAITHFUL**

## Independent proof revalidation

The proof checks the suffix calculation, exact returned view, and failed offset outcomes. The reviewer control rejects using capacity as the visible text end. The Go comparison observes backing identity for nonzero capacity.

Pinned Go 1.27.0 darwin/arm64 and compiled Lean agreed. Pinned native direct Go via a same-package overlay. Independent signed arithmetic and view geometry oracle. Includes pointer aliasing where capacity is positive, both storage widths, alternate backing states, signed extrema and spare capacity. 56,448 boundaries and 60,000 samples at seeds 17, 2718 and 65537.

Legal slice backing geometry and feasible lengths, including explicit nil and nonnil empty storage. Observes nil-receiver and bounds panic classes. Concurrency, corruption of slice headers and intentional mutation of the public Bytes result are outside scope.

## Prior review history

Previous verdict was FAITHFUL.

## Pinned replay

The full `index/suffixarray` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../../lean/GoLean/Index/Suffixarray/Accessors.lean) · [Comparison](../../../../difftest/index/suffixarray/accessors/check.go)

Evidence SHA-256: `7e966a64311cfe3eb1bcd49c15b07022976fe774da370366e1da90b15b7198ec`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b8cd57232c53bde2492eb2e1f303e07276acf37eaebd454e3c205bca3add406a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6a1264930426dc1403bb2b452531cbff62c58fa20e48eca6e2464451cb49dbfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b6d9b1581e4664f78b635b572a90f6730a3661fea65951d932b070396e836ca7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `462c02b45ac5c51442ca8c989f15de03c08b6ce2ea4578191d73820ed7ee3be0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bde9534db3c40a132392d80b403533ed54f865f6d3e4d39c01b05972c8e5ea61`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0eb134848a60e35b566c7a7bb14a1fecda0bbaa5b66023ce2af9dcdcb089a4ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3338dbcc758da74911dc0ef1af4006efac90892c720a90cb61bd491feb8c482f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d9cd2e6c46b1b45f1d6b81b7c8ebf3621b760fc59a768a9d169a148a490e446`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b75697df3eb1c32fa71414ebf3817031fc79eb9982fd5f892f8fc18c35073228`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `373465a1cd06ae00c2c028814440eeb3ada2f8f232ded01729b5fedfa2b1f621`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `85d9c69668499aa06985da8637b498189419330d0597dbec00d1b74e7464189a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d8d804800f49e1efb6079dd19596ee99ab89e02f3bf8bf7468fd800124386b2f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef0325b6ca0e097fb38545ee6ae1214adc823d17e43df3c416e651a29b5c37ca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6627b79dcd69f78c0a38a9de3042ad16a39ef661282befbb2dc5e8d3ccf8841f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c87931dd57551c722149230d89978a601ce2fd8965825071a8ef9e7a3ecd354b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4d6fd8ecdf163f0136435c0c3a1b9e0b32dc90449cd259c70621b9cc47694b3e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bc89db0e7b2ab595dc71be717ac4e0551fdd7ba97284cbbbe5c9be9af0291a2e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bab3acb546b74e9ced7ea1c22f5b28372595050fbed706219bd6e8644961e14d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93d84a1249c8046086741c018576bf4242d96499743819e257bd1bd989506871`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b48ac1fbd962c0a4553faf946f1e79b03523335fb74106f9cf19de25d23e8634`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e70b5c637e8c57170142f780b0f267a426e202aa254429c006af0050f179e8f0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a9f1518d50e07eac62f115abb4e7fbe9f92c4bb580b16a822df3df78cd0b7c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `13461b71b406191d702d5d5d6b59e1db6b68702d99b779455c0ee297f280a7b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f67fd08d6b86dcd7a6bffba4b893f89318a66aa89e3de5959386d043e24e484c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a86c0b89458bfb26518707a43cd388e53395490f7d1bd723d05fa6ed78e5aba0`.

I checked evidence commit `f00c370` against the Go 1.27.0 declarations. The chosen signed suffix index becomes the start of a one-sided byte slice. An offset at the visible end yields a zero-length view with remaining spare capacity. An offset above visible length panics even when within capacity.

I ran `go run ./difftest/index/suffixarray/accessors` and reproduced 56,448 boundary inputs and 20,000 cases each from seeds 17, 2718, and 65537 on pinned native darwin/arm64 and compiled Lean. Six independent literal fixtures passed both with `go run ./difftest/index/suffixarray/accessors/review`. The checks distinguish signed conversion, selected width, exact view capacity and nilness, index and nil-receiver panic classes, and backing contents. The scope assumes legal slice headers and sequential access. [Independent control](../../../../difftest/index/suffixarray/accessors/review/main.go)

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method takes the signed suffix offset from the selected limb and slices through the visible data end. The control detects substituting capacity for the visible end. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 56,448 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `13cda755dc6fec34c55d97af6990596fe0fb17262dad161502a3061cf55f903b`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
