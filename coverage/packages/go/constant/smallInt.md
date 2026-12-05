# Independent review of `go/constant.smallInt`

**Verdict: FAITHFUL**

The source uses magnitude bit length strictly below 4,096. Native controls distinguish both signs of 2^4095-1 from both signs of 2^4095. The theorem checks that zero counts as small.

The author scope covers signed int64 words and canonical arbitrary-precision integers. Nil internal pointers are exercised for rendering only. Storage and allocation internals are outside scope. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 336 fixed cases and 60,000 seeded cases at seeds 17, 2718 and 65537 on darwin/arm64. Eleven independent controls passed, including signed width transitions, multiword rendering and the final accepted and first rejected magnitude bit lengths.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/integer-render/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/IntegerRender.lean) · [Comparison](../../../../difftest/go/constant/integer-render/check.go)

Evidence SHA-256: `4ef5eb3c2294510abf69f1a98ed2a6a232f650bb3c1292869f1d321cd30ec0bb`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `8e3b14d8f87c12d3c19aa4a902efe9c98619a1cbe539bb9d6dde139ab63a6673`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `cf1730e65c6c17274dbba8e0814fddf6fdaf0a4767b033c81acd2eed6cdc9fc9`.

The source checks big.Int.BitLen strictly below 4,096. The model uses magnitude, so sign does not affect eligibility, and treats zero as zero bits.

The current replay passed 336 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 11 fixed reviewer fixtures passed against Go and Lean. Allowing a magnitude of exactly 4,096 bits failed a fixed fixture.

Previous fingerprint `653d42bc1c567d9a3948c4723861e1385a8873c138df38966d76c77a2075c0ab`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5387b4a57a74ffad22955b26a6db79c72dc0c02110726fe6088477763e8254b3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f5e7a4a797d2edc58e85ee5a215d0043751d2e252b53ef45e0d3543728465c92`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6f69a76d7f1760679d81d25cd575650ee053231a966182242d4400660c84b1a3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7b7ea7e5f926bc3bd276c190d435a12cf230e52de14f823a29673daa8c9aa449`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `16512be80b1b537a89303502c349d2caba2922154b6eb704e0dec26c426dce0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `361a525da3bce59b9de778feec10930a6a97db2d2657df96ac2090ca80da38a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c24d6cbd47211d5bfaced06a709201779489a1cfe68abc822fdc4388f4ab8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56488287de2ec0302248743ef8b5e3b7657f0f93c41edeb7f7dcecb9a8ff2efd`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93e74265c80eb11bf7d514d6a0b37c0a7b8c86d10cfa0be7fb116f14b372ef8b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30a4efedf99cee1829d89ecf892ed8c0a0f0edc7f371c7b1f78c50c94d8d00b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c416f4afb99c4d141e34c17cf3076f4f625575451354236c784feccd17fa0680`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a78b296e90566bc9e9799a7221381b3e48a46d9bf670309f2ebc8718684fb45f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc42307045da9076b0ac6cf5832dd9f6ec09dfd793649e4c790b3e7bd5e795b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1e64e68b03878282c42bef38ca25d7161ab9d502701b3b4f9727a72ccfe56a0e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc5518992ecd85a52e124a29f62c912d7f2683b2e341e1e853d7659c044f9903`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a792d2b615e2770defa98ebeba2738789894418d57ba991e183ef9d2e68d9685`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27cfd1f1f159774bad8bc5520fd43cc8356dfec9ed46a69cf823e8d1d1f20c42`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e02e7a82c393de9706258fd1bc9b8ed857bf37778eefeaf59323cc80ca70fc45`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a031ea1482bc4cbf100a367638c0b6896c35586f08d9420557de2c7b02068ab7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60a380ee4638d5f101afafe40dfd3a5862cb076873995aa6b9f444e556ca3500`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5638bdf8542be550f48afb7c74f8ac2ac2adfdfbd81de859383c9cfea2b422a9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e0d474fe68f1e5204db450a6025caf960c9510825638f230634d99cef30b3217`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `79afa6cdbca7eec6a700f49abb5db0407860d2e9052c850c0fec5081641bef1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b2a262fe6f1166b81b8ff6a2052733e4dc86d9731b5146f8f9a622d896268b55`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
