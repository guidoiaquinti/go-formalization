# Independent review of `math/big.Jacobi`

**Verdict: FAITHFUL**

Pinned Go 1.27.0 on darwin/arm64 and compiled Lean agreed with the prime-factor and Euler-criterion oracle on 4,355 exhaustive small pairs and 60,000 generated pairs from seeds 17, 2718 and 65537. All four registered properties passed the scoped kernel audit. The executable reviewer control checked eleven literal pairs against Go and Lean and checked that Go retained both operands.

The negative denominator changes the result for a negative numerator, including the unit case. Noncoprime operands return zero, repeated prime factors preserve the expected parity, and even denominators panic with their signed value in the diagnostic. Taking the absolute denominator early changed three fixtures. Removing reciprocity's sign flip changed the result for (3, 7). The restored driver passed again.

Scope is normalized nonnil integer operands and the mathematical result or pinned domain panic. Timing, allocations and raw backing storage are outside scope.

```sh
GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/jacobi/review
```
Evidence SHA-256: `eda10d72fea1736a10bbb6bea57c6f2de1861ab7ce5ea8a0a5e47f3f2231635c`

I independently replayed 4,355 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `5913d27124ee613023e5ffea5a452494c59289cd8d3419d54d33ac6eae83fa0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `312f8c5e5d521a071c0209bfecffefec6be6b4de63f6cb3d32f275484cc0d6d2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `32f01241e0482531f689b23960d5a56a0d54ffb700b74a7c1b83fe39a5c3f80d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `29c80b9870543cd1a849005860ed4bc18978f3d0882fdb1f9416e64b413e9430`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6d05f26af57958550ca4e91c23d2acb3c40f6694a199a71298544602521724c4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2d62e384e640678f3bacd45259710ff61b39b480f3161cb93c3f1c4dd43f9e81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `35471ccdd1c904510d1e8d65f4729e6a51699cd7eadd38cf56d158b2d2094653`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `11aa1b59fb314db326dc19e29c21ddd852c5b3c2f0786fae81404eaac20674ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `42f467fca5b938db3d6d3f467c8d75ea4a09280aeb196aec2ee0d545b9d52ab9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a64c4911a5e945850edd5d61b40a590a63882d9d78ce062252d33c08bae6c671`.
