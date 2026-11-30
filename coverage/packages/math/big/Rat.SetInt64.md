# Independent review of `math/big.Rat.SetInt64`

**Verdict: FAITHFUL**

Reviewed author commit `352c8ce` against pinned Go 1.27.0. The minimum signed word remains a negative numerator with denominator one.

Pinned Go, Lean and the Euclidean reduction oracle matched 4,056 fixed and 60,000 sampled inputs at seeds 17, 2718 and 65537. Four independent fixtures rejected eight incorrect results. The scope uses canonical inputs and separate receiver and operand storage. Native checks exercise receiver identity and copying. Limb layout and allocator behavior are outside scope.

Run the [reviewer control](../../../../difftest/math/big/rat-construct/review/main.go) with `GOTOOLCHAIN=go1.27.0 GOWORK=off go run ./difftest/math/big/rat-construct/review`.

Evidence SHA-256: `372e2359ee812179fe826a8f9589e75b1ee2dce72273960eb79eb2967a7517f1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `be7bdf35b6f7e7e86d6586cb139927109087f025daa40f080dbb57e5801752bf`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `91b6bb0dfc5ee14dc199921909535b1f10ee10505f0c0ccdce6f0563a2d1283b`.

I checked the packed runtime indexes, time dispatch, ZIP descriptors and legacy JSON additions against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f066a1858d66d9cd8c00db4ae94937cb7cd8907136f8c8b11527a3a20dd1b624`.

I independently replayed 4,056 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed. The local models, Go drivers and controls match the reviewed files. Previous digest `c61c2cea5c561d9feb1af9030e69dea894e89c18d022b369d7af8b9a977e2c12`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f7bc994ac201b331874f5d23451ee4b0b9ddffae8f81697cf91e5842c4c832a2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1a7e5e0a49ce4e98f9e60776493f9f6599a9777e92e62ae77ef1f99657ae068d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `47b50d8f2861659d55255ab292dad834ffe380fd6331943c8d2d6785903ca14b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c60f11542e14c11943d23ea7ea8e93cb2a69783cb3aaa71be07516b2e94a0a3a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `17cd4f5b25332f573232bae8832e35931de169c2187f3b4720058871267cc91b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `526627c48ecf6528dbebe9bd4d65f6e0d7c68dc42de2914145a7d76c416fe36c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b89f6a4580d3612a29cbac05da477549c5463901d8763d40bc55724d9e7c3411`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2f6fba1c2315fdcc5c51ca007fdc7d8a70f661e7e1418a691eb0a9cbf548a44c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e53938a1b46931b8665d0c605f2f5a55707f6de1d320feeb915a79d5a9e23806`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2a46f175d2e250597692844eb149d5af9c71dd126eef7ea114211f7b602bfe02`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `dc8d965ba1774f50757ea0ce6cea75048bca5496b0d324feee4bcba9db13c207`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fac61f90e2cbf4288fcf44a254838ae0e7abc3c2217cd803b97454aa1791eb07`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `491b2a454b29f71daa815b1dd3ea037aff0dc18c107a47dbb47b70668907a5ad`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `55702e06285288a5cf72e16f835d889aec7d34515756e392aeee91be46de3c79`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3afbfbc5356b46781e2c46c1c2bb4556e61c85cb7567bc134ad44adc32933e05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fed0bf77626c8f1e8f651016ff9404dc88918f655ee99a1b1a8c65514af5cfe3`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `bcf8f4feeb8258ed4e3bb97778b49bb74472419bbd38f125aaf53b0053709bc8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4792abca6d6a5538ab767e8f6cdb605a4d5f0dff970e618cebee80bbfd710732`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb808b8bfeb5c8a81c01d59c7717a03d8cd3b3d6380430b4aa4e741cd2cc0e6d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `efea85f93c9f8d7b86e1ce6c7c397a61e222155d273d24b2162365771e2a73c9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `73d807d122ccfeb1b9db3a35a91436da2178dd04d456a8d88909d21afce0dd90`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `879ccdf48d063b6e779c4db0e879bd8d3c04381253ab8d0914c5aa78624c3a53`.
