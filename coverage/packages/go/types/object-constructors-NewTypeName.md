# Independent review of `go/types.NewTypeName`

**Verdict: FAITHFUL**

Evidence SHA-256: `d1c7cfa8cbfa82166d4c8e7950b9ab04d70ea6ed3a20813493e5b9d6debed3e4`

The current Go 1.27.0 darwin/arm64 replay passed 60,864 Go and Lean rows across seeds 17, 2718 and 65537. Six fixed controls passed with rejection counts [5, 4, 5, 6, 5, 4, 4, 5, 5, 3, 4]. Inputs distinguish nil interfaces, typed nils and unrelated dynamic types, and check object and signature identities.

Previous fingerprint `8ba4650804c75372b5fe5d96a87e823d0ed0df18cd0a9de5d9827cc39dd4cd4c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7e07b4c4f8fe6bbcc727ecd7737e5b55f89c7a11b5948e6768388750cc602815`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b31eee69230b7c24ab655ef6ebd983bddff440a199fc5707a5b84abe8e6f8e0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ba207b1ca93d1c8b3681b033ca778565cb66f90fd5d072d4bfccbe2b9ec4133`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0425b231ddb5212609cec94e56e7d3f440f8f58f635c61ddea65e6311bd81d92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `712d2ec0ae30f9e02944aa6b508ef2cc3e304a98085acc706cc83adec1ad2e1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ee03c43685d2583ef03b38ec7202930d3a386dc2452584af3226dda2e24f2a1d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `469891fbdb0cdcaa64a4aba5e4b6a09041f53e9368b9291ac03e07ea066c09d0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2bd04bbd0aadcef4197c46158b8ecce89b6e369ccc5ca7e5868dbba17dc4058d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b81b159567284f34b0acaaf7b4284543e83935a229263d2aeea65e60f5a4b2c7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `890b6e1d4a4192c80bb8fe644ff3ba875ca7b8e7b95c3b5887a4786dfb875289`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a3668807185ce1d212697770c18072aec59ae177b4da9de5567eac13dbb98d4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2850d8523fbab1c3495eb6bdaef30bf2630e3ffec7ca5a8f665e0f192434b0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fdc30ab74b2e6f6879d2367a87d9f0a9af62a1e7f87425ebec4b9058669cc99b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cbe847a740f14ec26b86f450e6d0695a122e2537c3888f6bffb62f8e252d5e39`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bd7a7309d0877a0eff88b0542d70091823764beb447e9691888346ef61d3beca`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dd7be612255795e9823664aa5842106141ef1cc8440b29343e4e297c94d690a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8343c8aeeaad50d723edf3472341a18e2892c011d85ec35c1b2674474505f218`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `22f98658d3784b8cdbca3062fef09fc9f394ef094183507a5c55098f0c6dde31`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1f8eae98954c9b265a1bfec833cc23e4819007890543da06b9e08030ee671ef1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `10f941820c328504bf24844afa9d77cf221c0f1d217af1aa71e322e4f84e70ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70d75e6df0c414518a01fccc3160c9cf5f306cc83c653354c5637803bbdeb1e5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e27c1398f7730926c3fe221fb396766d6cdfb5279830700740f2f36070dc1af4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b29151ca80e367c30cd4e42bb158692c5f14a6fafa01926c09274da844c2f61d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d0b4e522e9fdca96391f5e186b1c6bf7ccd72d9bad5d637ca925aa2fa5c3100`.

The constructor retains the supplied type interface, including both absent and typed-nil values, and preserves the supplied metadata.

I checked the pinned Go 1.27.0 source in `src/go/types/object.go` against the model and replayed `go run ./difftest/go/types/object-constructors` on darwin/arm64. The direct comparison passed 864 boundary rows and 60,000 sampled rows with seeds 17, 2718 and 65537. The scoped Lean kernel audit passed.

`go run ./difftest/go/types/object-constructors/review` checks six fixed Go and Lean cases with literal expected outcomes. The fixed cases reject the output mutant for this declaration in 5 rows. Lean represents reference identity by tokens, and the native overlay checks actual pointers, allocation freshness and constructor defaults. Allocator internals and exact panic diagnostics are outside scope.
