# Independent review of `cmd/compile/internal/types.Type.IsInterface`

**Verdict: FAITHFUL**

The pinned predicate returns exact stored kind equality, as checked with positives and independent negative cases.

Pinned Go 1.27.0 and compiled Lean 4.35.0 matched the oracle on 60,600 cases with seeds 17, 2718 and 65537 on darwin/arm64. Thirteen independent fixed fixtures reject twelve mutants. The control also compares 60,000 full-width nonnegative array bounds at seeds 59, 149 and 307. The scoped Lean kernel axiom audit passed. The review covers ordinary initialized type metadata and the valid kinds for each accessor.

```sh
GOTOOLCHAIN=go1.27.0 go run ./difftest/cmd/compile/internal/types/composite-access/review
```

Evidence SHA-256: `0e593a54a135d0fd66fb7eeff71ee61253e31262b7e6c22754589627ed94b58e`

The current Go 1.27.0 darwin/arm64 replay passed 60,600 Go and Lean rows at seeds 17, 2718 and 65537. Thirteen fixed controls passed and rejected mutations with counts [1, 1, 2, 3, 1, 1, 1, 1, 1, 1, 1, 2], and 60,000 additional full-width array bounds matched in the reviewer run. The exact element pointer and channel direction remain part of the comparison.

Previous fingerprint `84d8ae1293cf8414de19f3841a33a7968d8effc1a3324a29a49a2ed405482587`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a6411c08b8096a93744393fec5f6d95c810fb8d9677c7f561a104deda508c1cc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5830de4b5d85a3608d73e53a58e63353cdaa562a9b7e4895a076fba759f15c89`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a11800af5557cb828ee39210266d15fba19e26794153eb90a99f67e257322e75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc76a92b6a4126418bdc3cdfc657225089fc9759a6b0f53ca611d6f8d4db9e20`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `20ab8bfe66bcb9de3dffffa1c511bcbfb5dae734aa99b71f9b6aa303698badd8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `64f3015b35c22473f9620eef642900e5bb456344c66459b6b2ffb9b27ad465be`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d342757de8025056f41bf2ec0299f4d58302994a2e47ba25e2648da3bde24ae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8139f2369cd9a24b57fbf06899760037a1d0ec33266b1fa66e83e09b45b652c0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d95943f3a19890bb6298cdbd3b8ae93202e9e4df83c469add58472fcf54070fe`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a99a815ac7bba52a277d536a2c150102604991d6548f0dd1c6e2259f2be2ae74`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e9110e89ec7a65a619d602be231a6bc11e6233767834337eb68d1df4b3ecef5c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `70970a9db3723606cb2e18419af049a7c34ad860fec95c7120f3a6cbf76116a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b3781630e6e9b54579cfb0259ba67970949e2556980eb2a54db28f35e5901707`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e948cbf8c5dc925873ce8d514569588b754426fec6f107929d77783c0f31f84a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9b98404f340eab42e8e55522d785ffbe86e3dfb4833598d92d5a10ee96ae511d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fbc619bad60231b73bcd57dfafe901eee009398cdc7dbfda0f817a86755343ec`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f44de0533010cf271f9a0d620dec1d58513e2152181571cea6298ff29f6b6812`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ec181858b6b3fa0f9728ccad00ba4ffa0d85678b00a56644426bb68682b1672b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b0cfa158c27ed2b45b28aca060fe27bd57cb06c5d4af800ed6e04ec2bdda467`.
