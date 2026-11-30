# Independent review of `net/url.Error.Timeout`

**Verdict: FAITHFUL**

Evidence SHA-256: `576c8e7cc14ad5d3240a5de25b9fa9d5d9db10305c70e4c44678bd7a4f1989f0`

Go calls Timeout only if the immediate error supplies that method. The model observes the callback result or panic, and native tests count calls and distinguish a typed nil receiver.

The current replay passed 3,325 boundary rows and 60,000 sampled rows using seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64. All 5 fixed reviewer fixtures passed against Go and Lean. Searching through an additional wrapped error or suppressing a callback panic failed controls.

Previous fingerprint `f3369d5539819ff44c6d3e04a0acab9d147b55b415301ea7d7c1b379bdc1dad8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e7207608df7d90180efdd1a118a0fab3fcb8212e571c47661d8a5904edf4e06b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `148f9535d237d1e13189cedeaca64e156adf93cf4a243ecdbe219f938ba92970`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4797b3b9d90caf80a5140cdee03aae5ec82046fefd0751f63191e50d4a50911d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e57ed603b4ec372689ef8a986483f81f721fa992878b60a7c8c00a7e8f65a9a5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0ebfd8104eccddf92313431f55ddf95cb9e633c7ef2258805eb3c141c385dd04`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3d5973c9af362ae4f357e9c9aa06db397fa7327fcf6c521938db7fb6c1325d05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e4e07bb9b6006ed0a6b9db8e1aa31f293752ad95cc6761a8296eb82e4edb6d05`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d9c2b063abc4c5dd43eb724613e3be66f7a30be16077b03ad110c7869ac47d47`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `de82a9b288266c51792e39d50c4333e2dc3d01bf4b049c4bd5558b00536d088f`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e692c3b2395a48cc1aa8edc61c9505b5f7b3194b7ef7c0e2c9e4d68433738af2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `805d933845fe4b9d3b2b84d102afd74dbb59f3e50be157948cb1c7c5c147caae`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `05b8c85326074a5cf4292f6de37d390214c93b14c560338f856cca8554ad39f1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5f72babbf7007664a47ff26c192706d42c61d7ecccc9f43f3580ff1b53389597`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4f44657dab1faca0afb18cddfb6ab6d1c23db2f44b59b8afbacf4c452cfb354a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `84135e03e9c96e0a9d4fa0a60450715cbbc8e579aef1426322ac0c6c865ffe36`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `56aba26817d6a4c8ad491d460fbcb2350053572d03bd43004d5b7f652c468f5e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `eaa0a334516101b90b70d108f5bdb52634436576f249346fd477ee952ff9366c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8b3aa5fe758eb1a729b564e4e361afeb6f7c4a4d1f692dcc6c85c9e3899fbee2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a3d6e9f900cb52c8635088908b8858dd3d0bc1f2edd92b3ef5ad95361e79f113`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1b339738aa109221c806de46f62c65bbba1c68f7e6325d3459cebcef9dcb99b7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `aff78048bfe732fb29753ed0eed05c88e069db8b337ec7fa18c90436db9e1b9e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `30e7add7299d68da8a4027bf92f4cb8842c0d14d5208c561a88604ec784bc2da`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e5b7b5d8a9803cb14da17f95c6a0d02876cb6408171575c2941ee729b0d7fe6c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `93dd4ca193ab756ff4631d29376b5eb1acc477bc615ae28829ccbadc1c4189b0`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a12e335f2fbdfc3b03ff1151bc092d4cfa7525e906d18df8b1867e460628a5c7`.

I reviewed evidence commit `de25499` against pinned Go 1.27.0 `src/net/url/url.go`. Pinned Go asserts the Timeout capability on the immediate error interface. An outer wrapper with only Unwrap leaves that capability absent. Native fixtures check call count, independent Temporary behavior and the exact panic value when a typed nil implements Timeout.

The pinned comparison at `go run ./difftest/net/url/error-methods` passed 3,325 fixed rows and 20,000 sampled rows per seed for 17, 2718 and 65537 on darwin/arm64. Five independent cases passed with `go run ./difftest/net/url/error-methods/review` and rejected nine altered outcomes across the group. I regenerated the Unicode quote-print intervals using the pinned generator and obtained identical bytes. The underlying pinned strconv.IsPrint and unicode.IsPrint agreed on every code point from 0 through 0x10ffff. The scoped kernel audit passed. Nested error rendering and callback implementation remain supplied model inputs. [Independent control](../../../../difftest/net/url/error-methods/review/main.go)

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
