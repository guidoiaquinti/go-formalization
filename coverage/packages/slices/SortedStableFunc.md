# Independent review of `slices.SortedStableFunc`

**Verdict: FAITHFUL**

## Pinned replay

The full `slices` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Slices/PublicStable.lean) · [Comparison](../../../difftest/slices/public-stable/check.go)

Evidence SHA-256: `12f674dd5e3c6ba60915d279c94b989611273b7aa4cf8a8cc2ca368f445e1e3a`

## Independent review, 2026-11-28

The source fully collects before running its stable comparator sort and preserves the order of equal occurrences. The new control runs a comparator that exchanges ties and distinguishes the tagged output. Differential samples used seeds 17, 2718 and 65537. The registered control passed with pinned Go 1.27.0 on darwin/arm64.

The previous digest was `e17e331387928bda14652f882e1ed588f7dba88535765306afc4ce3f5feb4dca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `666b9e676d547f6e9310e5438bad01fcc51a3c4db9c56461f4458b1cf2667cc1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9fb93e59dc9a4b9a81d0b5996831536409329cf4689ff7fcbb181878e751d719`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `04ab5f9bab657bd1d1df0bbd4f808ecb975579d8df1f5d7e153ceb3c2e0bd80b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ff36fbdcf289b8f7dd7d77d1bb2bf67c20b219c5f82fffd0e56f036f39e0c55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4ae535dd9cb0dbd4ec80cbcd0f33f7de2614b81f75b4055c11f0113721cf79d1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `623d78b18fdb262d1776b03f50d58e9b89ecbfdd1db84e465af04b3b64ab8b8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `be1cd943bd56c7d4dcc71a39f670032c6546a61c0c7f5fa1204e066f6466fce3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5227bc3cc8fd3f8268cbf525c0e6d1010bf6cbdec344dd7be1f083c801e04a08`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed001b5452b630b473e4c47926747d92364b156577209f0ddd387f9a191b08fd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e6b0604df8fad2f3cc1bc641897bbcdcec7e624ebe24f68d214bea5ad4db595`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fa46f8bb396ec6f1435e44f8c4373d9843451bd83100fddc0f7316b4bfb0057`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `888b4734ea7234af40811a2ab60e49c13333316f385ae7b8b0232258e3824a74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cf1d634740a7a826ed33ba6095c4acea8c0880f35841e2ffd14dfdaf1eb4209`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e8f2c8fb9237b72229529638b8c0655a462809165bd59304194bb515cb34d429`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6fc0b9a0bfd59f169a1fd3776132f3139d0beb318dd6630283b9bc126b4979aa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5037a8fa902e08528e1fc40e2955d3f429d517789262ec15169f885eb7ccb1e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f0bd32f8ab016544e336bfbec551d606a2333014a36eabf53fd63a059fc2dab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `37a4ff64ac508934b7bb72cacb29f6de5728cbe6aea090b4cad79f5b538070e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6aee96fafa3b09cf0ddd9dc24d4c7adb789284f6a0a67e0b9cc5edf30f87104c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e16dff775620074daf77c835b875f7dfa7852ee881a0ee08c8ba81f77c836c3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5eb977420455f8958933e78144bd3002cf08f15cab446b044db4d8b7aafa26c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0844053cbb300acf5b917492da1b25405e6bede31ee1a8c825cc75d47cf9b39b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ac7ff58974263b2d45424013f6fbcd789ea11b37cc07fabc28ed1c876b96d718`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38d19d402606bd521e0c11e2adfa1672bcc22e34ec93b5cd67b9bd06d932aa7c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a029ab723cf77aae99f4ffb2d732ba141c6c2bbacb272df085b35247a8ade99`.

I checked evidence commit `68ee474` against Go 1.27.0. The public wrapper collects the finite producer before sorting. The model checks producer failure before invoking the comparator, returns nil for empty collection, and preserves stable order with a consistent comparator.

I ran `go run ./difftest/slices/public-stable` and reproduced 3,287 boundaries and 20,000 cases each at seeds 17, 2718 and 65537. The independent `go run ./difftest/slices/final-trio/review` checked four literal stable-sort Lean rows and matching pinned native observations. The comparator checks the completed producer acknowledgement count on each call. A producer panic after two yields must escape without any comparison. Tagged equal keys keep their original order, and an empty producer returns nil without calling a nil comparator. The scope covers finite producer and comparator scripts and excludes allocation and concurrent or reentrant use. [Independent control](../../../difftest/slices/final-trio/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
