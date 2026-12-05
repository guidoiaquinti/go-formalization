# Independent review of `go/constant.ToComplex`

**Verdict: FAITHFUL**

Supported scalar representations pair with compact imaginary zero, and complex values are returned unchanged. The control checks representation identity of rational and float operands. Absent, boolean and string representations give Unknown.

The author scope covers canonical value representations, finite acyclic complex values, Unknown, nil interfaces and typed-nil strings. Scalar payloads are abstract identity tokens and panic is modeled as a generic outcome. The scoped Lean axiom audit found only permitted dependencies.

Pinned Go 1.27.0 and Lean passed 200 fixed and 60,000 sampled cases at seeds 17, 2718 and 65537 on darwin/arm64. Eight independent literal controls passed. Reversing kind-check order disagrees on the two nil and Unknown permutations. Swapping components disagrees on the nested projection and scalar promotion controls.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/go/constant/complex-components/review
```

## Pinned replay

The full `go/constant` verification on Go 1.27.0 darwin/arm64 passed this declaration's registered comparison and independent control. The verdict applies to the recorded carrier, value, and error observations.

[Model](../../../../lean/GoLean/Go/Constant/ComplexComponents.lean) · [Comparison](../../../../difftest/go/constant/complex-components/check.go)

Evidence SHA-256: `bdc9f88ba905e258a4ccba0bba7aac8620b80c51700d687f53ba7174914c17af`

I compared the integrated ToInt and URL reference-resolution changes with the scoped evidence. The previously reviewed model, Go comparison and reviewer control are unchanged. The test counts and mutation outcomes recorded in this note still apply.

Previous fingerprint `bae431a86a13aaf4af15055a3b48c22ddec867882f5cc295a869e38a5ddd4c7d`.

I checked the integrated parser, constant conversion, and control changes for relevance. The scoped model, Go comparison, and reviewer control match the independently replayed evidence. The tests and mutation results recorded in this note still apply.

Previous fingerprint `916d86bc4dcdd77a0f00eeb53c3ededb056b2c660cde2ba7df4b5ff54ed22fdd`.

The pinned switch embeds a real numeric value with compact zero and passes an existing complex value through unchanged. The model and Go overlay also agree on Unknown for unsupported values.

The current replay passed 200 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 8 fixed reviewer fixtures passed against Go and Lean. Replacing an existing imaginary component with zero failed the nested fixture.

Previous fingerprint `86862491c639a001677ef9de5bb984f06421b3347f45a90efffb60fa99f5e3b6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `26de12ac9c7ab55eff189d62911b44d06669ce4fc6159194a8b5880b06cf1ea4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89573c949df580b4c90cd6328362d4ba163bf60ed996e38e6b4b9d35abb1fafb`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b9981a4304548dad0efd8f41c95db6598b2d28397188277673e913c34b784673`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0a6f02d642f1b37797ed37280cdf23edcc552eb4cb52adfee52f21088eeeb552`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `287ab5c431dac30825f4ed306dcb82e9f10909b098bfa86e5142d98bc753d484`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dfffc0c7396adb4ddec7177b5257e4febcacc64abbf9fc859733657261bb68b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `995cfade29998ae6015c661ca4e20c8663b5d481d4387bb0babbce23720ebc27`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `60582df369cd22602ae4fee13d395abc7f9d5a07f2b6bb5c0a05756238c68962`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `95278e6b9761696485f2119edebb8c9f59871c1f9c1b1b3ddcff246a2d0778f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eb03b51178ff1436fd2202120991c7496134829f1f0d5f9def555f185e0c731c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a285ee8b707360f501a23aa53331c26e093b134ba21847a58bcb709590b600d8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `624a0b13e276879f04b9c3131cbc99f0399400debb8aef88a81bc8e74126013c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6be1803b8501cd5f70f0150bbb9012628624a846de0f6e371a1dc843f0d987f2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5960b5304316d252734f7c1696038ed5a5a4183f4aea9bb139d4ceb7edae27df`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `704d92eaa2ebfc0b8c50550b3ba437f0ed579c4a3e3f56e1f99f74b557bde65e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1ff33b64ca357bd2ea04c1f36a153e7d5ecda66304b15b4601d3fd3cf3ab69e6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0199512f580eaccee336679dd1277936a49ebad02bee506242fd02b21d4e4da6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aab1b170ed636376b6ee649ca8ef41e1ae00ccf22dcc7ed21502b08d933be493`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0e50159fe83d66162b925e6855982e325c069a11d8fbcf01c8045d46eab0bbd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a5a71f57262441d954d476b05ef8f1a7ad89c95b80e0b9b7f963aee5bac0e9e8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `380fd735d573ac582fce93af4afdd2e3acd8da9b2d54cde9f16f69dfba355012`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e06167e4c25670f4b559b7876c827c9f3e6b611a4f3da76c52f905f09143b8fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `af2c843e32aec8c7fb24fa9822e4e21d6cc13505deb84c19f5276c1637b51e91`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
