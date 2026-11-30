# Independent review of `math/big.Int.Float64`

**Verdict: FAITHFUL**

Evidence SHA-256: `b9bb7b8adab431d48598facfc6deb189b5282a429162f7f575a0998af6ab1b21`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `77bc2694c4801cbd3bb963bff5ccc127d79570a49368ab190d8ca97519d7627c`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `a6d7dbf3305e163d62ba6bff15f499adf63fe7a01c963f6b2b870d643517c8e4`.

I independently replayed 203 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped model, Go driver and control match the reviewed files. Previous digest `cad78ee7282db55cd3d8d212a63fd744a9bf93d4bcc5051962a78178463e1552`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d74e08dc5e074bd2ee29104f4012dc6184863ad23ddf0a7f6ff120977e381244`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0de01a1e966a68071b88e132e70a247b427d155f42afe077459266ded675fb68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b313b5aeea1761d780b245122e3c63a2b7501347d43ead25286b0da2b8583db4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e7f99fe60fe0187203b88089ede8c4e8a349242e636ad71d0876d18218e24a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef330ca51c3b225f495239a952222cecc2a159b3aee63489ee5c583ebf67013d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8e9bc65facfe8d0f30a7c4740909029c7d826f147ef47d30df9b0e247936799c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e882871fd57f3139844d927ba0a0fd8a39f512d52ab7444c39dc8680309d2e9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa6661b2acf7d3dc83f753b1dcb1583c1d802d96b50884a945a0d2f76a16c541`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ff0ae6b540d3e1d6d4a2b87a75dedabe9d34d4d61a0f7a0eb0fa3489eee75ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `566d1b391cf76decb4942b4503a7429af00bb3abff9d97b3ecfc3b79ee6b8bd7`.

Returns the nearest binary64 representation and signed accuracy for an integer, including exact zero and signed overflow. The fast path converts exactly representable small integers and handles zero directly. Other values use the Float conversion path with nearest-even rounding. I verified packed bits, signed accuracy, and unchanged input value against the pinned native method.

Pinned Go 1.27.0 and compiled Lean agree on 203 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Ten independent literal fixtures exercise even and odd halfway cases beyond 53 bits, negative rounding direction, a large exact power of two, and the binary64 overflow midpoint and its predecessor for both signs. The controls reject forced lower tie rounding, forced maximum finite output at the infinity midpoint, and reporting every result as exact. The claim covers canonical integers within the registered bit-length bounds. Limb layout is outside scope. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/math/big/int-float64/review
```

Evidence SHA-256: `Evidence SHA-256: `7ba461b55f9172ea726ac5a2b0fbc609e6a65d9c6f118fa4cbc65c94777205d7``
