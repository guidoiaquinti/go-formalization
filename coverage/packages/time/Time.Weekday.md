# Independent review of `time.Time.Weekday`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/LocalFields.lean) · [Comparison](../../../difftest/time/local-fields/check.go)

Evidence SHA-256: `c5b3c5365f5b23095bbe989836c31835b8e229460544c2357a1e4f5a925a2753`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ebb0ac4a837b02ec8671a1d4ae2032ecfb4d9fff4aad78613629b84557c8bec9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4fe252c9955fd5e625079f78742d311fb62de062c38f5973961e3762d7a92b49`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `961b5e06679ab39cdec5e22b44d1839508bd6f44159ba0a7af3d8a8cce1c9cbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2692fbed6a297d63d8ae8cb8b7421251ae749d7b448aa39aeef4f63eb5801044`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ceb09e4da4008204ff8f6d81569a36819fcd4b14cb93402819a601e2b27f07c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e603088a641f70557dad62a6a81076b0ba12899fa93acec38db75e252afba1b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3cdb43bf296ff284480daa06a21093f5984107919f5f64f053a01eb4acb8ae41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7288450947e3cbe4a515f4a5dc7b396c223b0486268dbafa16d596db5b30ce7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8ab4d8a8d92d1e3e61583aef03c78f2d17b830a89ad1c73c2506e086e06dc9d6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b74743e9ca8d343a389a8a12c317950c74ae547d6589a49c279f4b219c3483f8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3042d2af25d36f3851a8a531bd6b5071ffae8fb827622c80147c6e453d7c1deb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1dd7b772edd9d96911f050adfa14f8baf0c4b6270ed42119dbec071de8764ca6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20a13bd322b49a5a102250aae538f618e12474a8f7c90b317a3d880b3bc8aa8c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cbcc568d827a2df1e0cb1207b4cebfe21870c61196bc08545c43005806cabba`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `acebcbd766988ec4357c1a90704d36e34729b8bb4157c78a3ad52bd5f05a387c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a5b6be1a20155867fc0d56e10898d191506b8204d3db396ead5d5910ea3d738`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38fd929543cf8e8cb66cbf6a80c5339f7f413eafbd487b82926a0ad8fe31d0f9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95c48c6f890cae2980a18de34f890ae97a197501872273af34f09bd0552b04ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9c20a129d77b063652acc3e46b8295de27fa9b2f16d0e0db665512e92b6bda3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `325644db7f5f99f47c6f49f6ca6405060e4c0eb67be69c29247b2d3faa3ce905`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1c2445412656d95d10ad8e7bfc538cbaefafc2884021691c49b7cc35f982f362`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `441de913edfdd870953f9db8db1dfbcd4b2bb66033791db469dd08d4b80d422a`.

Returns the local weekday. The pinned source selects UTC or the cached/resolved offset before unsigned March-epoch conversion. The calendar and clock fields use the resulting local day and second. I checked the half-open cache bounds, native integer conversion, and the correspondence of this field to the registered model and theorem.

Pinned Go 1.27.0 and compiled Lean agree on 3,672 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Five independent literal fixtures exercise UTC, the epoch and a zone transition, offset crossing of a day boundary, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/local-fields/review
```

Previous evidence digest: `af831bc16b0f51563ebd3eee05876620e3a35e60787d176fd9203b264b468ff2`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method uses weekday of the local absolute day. Independent fixtures distinguish a change of local day induced by an offset. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 3,672 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `081349d6fbdc84863459c91f8b8f8e53cd1a06136787c61e5c59db9b59b07386`.
