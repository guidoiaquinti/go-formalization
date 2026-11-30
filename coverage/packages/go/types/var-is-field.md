# Independent review of `go/types.Var.IsField`

**Verdict: FAITHFUL**

Reviewed author commit `f0de01f` against Go 1.27.0 `src/go/types/object.go`. Tests exact equality with FieldVar. A nil receiver faults.

Pinned native and Lean matched 1,536 fixed and 60,000 sampled rows at seeds 17, 2718 and 65537. Four independent literal fixtures matched both. The control detected testing the embedded flag instead in 3 fixtures. Replay with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/go/types/variable-state/review` after building `godiff-go-types-variable-state`.

Lean uses abstract pointer and type identity tokens. Native compares the actual constructor and origin pointers, exact type interfaces including typed nil, raw names and nil outcomes.

Evidence SHA-256: `fc796729f78a88ba5442b1b471130fddc53a3bad7e9b324984fc9e63be9586a3`

The current Go 1.27.0 darwin/arm64 replay passed 61,536 Go and Lean rows across seeds 17, 2718 and 65537. Four fixed controls passed with rejection counts [4, 4, 4, 2, 4, 3, 3, 3, 3, 3, 3]. The direct overlay distinguishes raw kind values, allocated pointer identity, embedded flags and origin fallback.

Previous fingerprint `339a648877469f9614e6ffce7e29786556e03769e08dd8cbca039dea930350fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b1809e452dff7e2f89a8942b5691a672ee5e981d018eab166b0fd68294cccfbe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9ded8046e12b906c640999384664277dee56e9e04843879919f04a24c98d2b7b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c7f87e598a4bae802001bc6dbc7f1a2a77baf26eb7906fb5da79cfc9d3517ba3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aa1605e3cf5083c06ff8039feb0199cdb886fce195b9b689100f819022c29655`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `15271b64c2acf47b76c1cad1bac8f6d55b39d097ef774c24f406d0919b44e933`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ce3e4d30dc05f536decef9d4bd9b9bc3e3438e908a1792d217b0c0968555fa2a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3a77c4e7f8ea650f339e9a9a6dbb6f29bd0b239f011037d95deac74c5c4450f7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `792c75b85b322c360be4bdc9aa84af408e4aa9e3d850b7a9b73dd84e2057d35a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `67803ced3921aa62fa010394688a0b501cd18a2af5716cbfb8728b4417b78701`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `69750bce0f4d093fda2356d355fb72e042e19cfe35f8fc1ae0a5c7e6223baab0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d084602a2ae870ffbe168145ced2e8fd5d12d0b28bb86c5d5121807e5f460233`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3289c85198dc12d4ce9cd4aa18097ea3f27367e60837b6971218f2f1e6ff9079`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4e64164542dbe872ca9440921a571f2f8d06b30986aebce7fa2848db9e4f564c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `38950fc47f6b97ccb535924390e8d9f44a0b0fcdeee1690eac673e5c32dc6651`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `89d521dbe82511cf30de5c8331083f4232d39a635e17c00f13595e165e071331`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2ef069f3ea8d358464ff90f0540b8005955d636f22ae003a8a30d2966aa7b136`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `320b3419a44be58c62aa71d5004353ce493c797c5068722248178b3ed025846b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `245cf547877ff7cb906544bcfb93af16fd95690dfd715d9ec1d7ed931fa7dca2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eac382bdc7b2878821d3718a4e69210bfe818c7111ee674855c33589fcf78fa9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9396cf30de8a16f1d47762b9dc56250be936c39a86c76dc1067c7b935769546a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3cf49dbb64d073699e3cc62e1f97a300925dbef26b0c0438523f97bc108e270`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `383a156973b8de030aa1cc0f4e01a6eb9413df46f1f55e0a21f4fa24a3138475`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `599847a6e51c9741b538b8cfb911e8b33b33618f537ee3f8a77768caa3a7dfa5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9bedc8e1b73910cfa7d6a87955775de6bbab741c4bbd6b149a72df32aae8c365`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca046ec1f608649bfff98477363f30154c8cdc885bbe531f3177b46e67b7c64c`.
