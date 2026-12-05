# Independent review of `time.ParseError.Error`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/DurationParse.lean) · [Comparison](../../../difftest/time/duration-parse/check.go)

Evidence SHA-256: `d9d39415aa59aac677e1a2389e4e6e1c2f7cb461eb205b446fe3d4f9dac96443`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d535381aadd2b65c47b8199b1d6d823f7c0c65c5bd78b36f899e730783b0d68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8170b10ab92fa4f456d6c711a10fb3cf921838cbac3c47bdf6b7259cc9439983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7325505eaa5cbe5b75523cc55ca195e5fd64027f810181056e2dae6b53385cdb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bb8b275fa467fdabadf9a2089099c5cebed157fece5cef838717d94a1f7bcadf`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d962143c52665d7bc06fe65e05047a31f5809626b9afad4eeac813eb901c6c6b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a9459a4b00ea26e6ab247078bbc2ee3317415ee96ea1048e6fff66e2173d088`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a4590cb8952c2fd8ba77b48d1ade9f22abcfeeadb049cf80a6b08847f1aa48ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92616341aee0ab4a6d220a81bc58152885e35a88f29da4a1f1dc1ce528cf51a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `907110c7a86dacb79b12e8733da42ecd21164fc9208c2a9364e91eefbff79b2b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8cf1e45e017a2c322031da991ae80624e0ca8a588617895758cdb4367688e520`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5fba8f089a0e8df843075e044ccac121c8e49fc64a5df9b2f32b6b1b839abffa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce40ef986bd8d843b9f8cba48ab6831f7c12c7e5fd2d3a9a8d7081ee63df17c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d66a8a4d22b4b9bf63ded5ff405e9de2d407ed9de059290d4c9dce7d580d1e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c4292f750e55817d058bf6bf1663eab646ba7a0f32bad5205ee2010b2c2136ee`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d865c1512a5fb55a033531994d0c681cc6c3412c600bf7c680e5c849b5932a22`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8833419b03d69c9274213ef9cd26c76dfd354bc6a54539f3b588e5195b52648e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4653f423d8d041d8205a6b5896db56bd5664056c9569e34910a8d8574cc486b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8fff5a5aacd1afc6fac2fe24e07dd01afc7ee1efab72d467ebe642400368184b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `72dfd16331b57284b83cb57d58783ed067030bea8e564b103a808a6d0a6e8281`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5b7ab36072da9cff620d8a19f3cd7f42215663dc139c2692f6e9f5557a631309`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `118ca8af44c2ce38b027dac5ceeedaa7eb303d689694afd714b899ad5abd20ab`.

Formats the detailed parsing error or appends the custom message verbatim when it is present. The pinned source accumulates integral and fractional duration components, with binary64 fractional conversion and signed range checks. Diagnostics preserve raw custom messages and escape input bytes, including valid UTF-8 and malformed bytes, using lowercase hexadecimal. DEL remains literal.

Pinned Go 1.27.0 and compiled Lean agree on 310 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise fractional hours and microseconds, the signed minimum, a malformed unit, the replacement rune and DEL. The reviewer checks reject a changed result for each declaration. The formatting claim covers nonnil error receivers. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/duration-parse/review
```

Previous evidence digest: `7cdd3350309249b54169d96b40a15e0fbcb04292a43f140a030678858cbe6932`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. A custom message is appended verbatim. The empty-message branch includes quoted layout, input and offending elements. Omitting the detailed branch failed three independent fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 310 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `ffcefe8b85096851bfa9539001a658831136fa2f2f7cf8a318d41dc4d7ce9495`.
