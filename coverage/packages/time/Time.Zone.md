# Independent review of `time.Time.Zone`

**Verdict: FAITHFUL**

## Pinned replay

The full `time` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the inputs and observations in the registry.

[Model](../../../lean/GoLean/Time/ZoneFields.lean) · [Comparison](../../../difftest/time/zone-fields/check.go)

Evidence SHA-256: `8eb3adcce4c8ab79e008b3dbca2bc86e64cfd4e0d28787a9c71a2b31409f3473`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3d8b598d215828918f689fc0ecdd048f9bd9c867591c5d060f5b3ddda46ae81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `75856497335ade6fcc14ed622d4ab0449d3745af85642635e84a9339e49922da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a62e249f2314bfe702377278a57050846e0689dc1f49e8c0a4cdc87159ac6706`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `06456fc74811102e53893ebf561fd284443c8d485505c6df13d8a3407192ac68`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `92c65f98fd47e9ce7ed6f036e3968b731d0421f6185513e90f59d3bef5452f56`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `50e7f585c84398902887a55ea61e14587591bb99324b100be10cec22cc7ba001`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b901947e9a4550f07238196a28d2fe6ba0142ea1042c452ed0043b0eb979b842`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a1e6f302db8ec95676d6afccf6ea878cc8803894b94a177f9bcdf61d23fe898c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47c57bb5d54952cafafa9d30408e37e0bcd17d1b58910dc7dc270b9947c771ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7a15be72bc89111f4ce12a87b17224bfb2b2a963980ace75f6b7cedf1e37b332`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `480d5edf40d9eef2697c68e0d66af507809873e8658873531a2eace054abdc75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f23b9c91f23c2a9abfad0b0140e7a428fdecd15c172e7e2524a52c8887d5daa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3070d8160799b448077e5e2117bb5d45ef613c7c1426def0921872a0799109be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0383642ef69b033bec845ee01ffc5a47dbb1020b083f0c4672c9361d3879d268`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56738b3f7bb8a8398713e1a6bfbd2d0fa10a0ebdec09d259df5edce51c9a2764`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c3f9d8884674151b93ecfea55f5d4fe9c9dc8a7a99f4b4a3a0de6973954987e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f807cca34a41478340918154cde0c16078dde8702e7413fd78f1e1728d109c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67a2fbe4cb0807ceaab6dc524b4cfa8b2bb5b442d79cd66096b3a681b2efbe78`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `62799ca79cfcfc1fb6c7b56c1c5d2906fdf102bb2a06cb7fd558f1b8b29cda55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fd580f5573547839eab8847e650c056f77f845a6d23faa10c69a58bb105d5e24`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ef8a0646bd3edf0b16f7043b1c0edea772e9ea3aadb4041d542c36e6977aad41`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `01794d31233fdad8bbad2229f98ae2105b3768e38a2d796591654197ed7355dd`.

Returns the resolved zone name and UTC offset. The pinned source uses the resolved location fields for zone queries. A missing bound produces zero Time and a finite bound retains the location. The legacy functions convert between January and March epochs modulo the unsigned word width, use a zero-based day of year, and ignore the full-date flag.

Pinned Go 1.27.0 and compiled Lean agree on 1,452 fixed rows and 60,000 sampled rows at seeds 17, 2718 and 65537 on darwin/arm64. Four independent literal fixtures exercise UTC, the epoch and a zone transition, finite cached bounds, sentinel bounds, and leap day. The reviewer checks reject a changed result for each declaration. Native fixtures use fixed locations, and the Lean model receives the resolved lookup result. Environment-driven Local initialization and general zone-table lookup are outside the claim. The scoped Lean axiom audit passed.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/time/zone-fields/review
```

Previous evidence digest: `08307c99d19d283531b2b28264b45a1850aac2e060cb106a85e87d97e0dd3761`.

## Independent re-review on 2026-11-28

Compared the source, Lean theorem, and differential oracle. The method returns the name and offset from the zone lookup at decoded Unix seconds. The control rejected always returning UTC on three of four fixtures. Go 1.27.0 darwin/arm64 and Lean 4.35.0 agreed on 1,452 boundary cases and 60,000 samples across seeds 17, 2718 and 65537.

Previous evidence fingerprint `8493bab0cda209c3648b16f0766dee03753c553c56f58acd3974a6b6c38f41cc`.
