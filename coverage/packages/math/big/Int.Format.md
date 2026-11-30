# Independent review of `math/big.Int.Format`

**Verdict: FAITHFUL**

Evidence SHA-256: `b4fdbb27dc788b6c9df221414b0ad6e11360a7893b2ba884d11bc4d932af8565`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `763a4f5c3e1ff39c97e84ed257b854e59a0e38ddaa95f63c40ff0cf08f7804ef`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `887c623f19b1a2a339f343ce33598ca701a87b3c857a299fea87cfb12c937600`.

I independently replayed 5,120 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `b3cc5bd05fc9389e289509836f36818278727cece2c103488e1a740fdf6ec15e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `76d8a248d80951a18d759b5b13cc6ee584ea753165cf000f5e5feaee747d9e19`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4a17b7a6dd14a17a5d6c7639bc9a77ca8362fc7acbc5f9a7f48762f293623b70`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ad4c9595e78e08587e8afa0afe632b731e9677d26909acedc5224e1ca01845e2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `07c9064bccba622e594a25d94d24095ed8b2116885c15703847b1f87fbd81969`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9d8c4ab760dc6cef196fbd020fbbeafc07a38f5a7790b153641af786bd8cfcfe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `196ca7aa60e547d4b97e0e238e1c91b082b648839072986a699b9adcd5d80a25`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `092adf3a0ff1db61569d9d74851b38acd0d1446227a122e48e38848022d735ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c25435b4140d4c4faa75504144cc308db568107288d5feb0a8e788ef6da4d3f3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0021b0a860c61b6a3c63af51cc4d8eb607997801b699f0acaff1e74cb90cb6b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d26e247e1fba373baa19a2296e6b5f096e47997a36329934955dc97fa98d7835`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6403b440e0800d5336f47e7117accb6e76ac7c04d6e458239a91c50dcb2b323a`.

Writes the pinned Int formatting output for numeric verbs, sign flags, prefixes, field width, precision and justification. Includes the nil marker and unsupported verb diagnostic. I checked precedence of sign, prefix, width and precision, including empty formatting for zero with zero precision. Unsupported verbs precede the nil-receiver branch. Native writer traces check the one-byte ByteWriter path, then StringWriter when available, then Write, and no writes for empty text or nonpositive count.

Pinned Go 1.27.0 and compiled Lean agree on 5,120 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise sign before prefix and zeros, left justification, zero precision, a non-ASCII unsupported verb on nil, and complete native writes using all three dispatch methods. The reviewer checks reject a changed result for each declaration. The claim covers the registered ordinary input and complete writer domain. Writer failures and storage allocation are outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-format/review
```

Evidence SHA-256: `Evidence SHA-256: `a45dd89b6500e2717e5537e2a9f94b72e902fc1f9ceb6f9717d5929ec5a9b680``
