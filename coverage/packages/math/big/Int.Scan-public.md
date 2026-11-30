# Independent review of `math/big.Int.Scan`

**Verdict: FAITHFUL**

The native wrapper passes the pinned fmt.Fscan state through to the method and reads the remaining bytes from that same state. Leading ASCII whitespace is skipped before verb validation. The decimal and hexadecimal controls check that the verb controls the prefix boundary, including a fixed base-16 scan of a string beginning with a base-inference marker.

Pinned Go 1.27.0 and compiled Lean agreed on 61,050 rows, with 1,050 fixed cases and 20,000 sampled cases per seed for 17, 2718 and 65537. The independent control checks five literal rows and rejects five wrong expectations across the three methods. The scoped kernel audit passed the registered theorems. Scope is bounded ASCII input, an initial signed int64 and a nonnil receiver. The differential compares the error message and decimal receiver value. [Independent control](../../../../difftest/math/big/int-read/review/main.go)

Run the control with `go run ./difftest/math/big/int-read/review`.

Evidence SHA-256: `e7284ae34579f80f6e71d3581b6e6d8857566d412413ea401c0b0f83b8b7e7a4`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `2cae723ef3d3597ec7e335cb52b1d2836fc7bf3b63d421ca63b233222d356575`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `f700c3a727118cac56b518532517e31b56b46c8308d353809e3453f6fece2864`.

I independently replayed 1,050 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered reviewer control passed, and the previously recorded native and modeled profile boundaries still apply. Previous digest `dbbd1ede5e80b5e711bc06ee229bf5069e28f1ca5d59e96645be561839e3e18b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `8397b713f19426308c9e165898c55e886487cda251d85f3d2ed9ca00684074d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ca94573c4755baeaca71dfd5a24988071d1af6e6c26acae4891051d1ad886cd7`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `430d73b44e4fafa4f124fbf5f4661336eba50cc4c8ee8d91bfac007ba890b77d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `0d9f7bcaa90e3c28ad35459767da71b7a55353b1a5af4bbec45d54fa231cae13`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `7f156e45777158e550e75e941f57999102b938977a4f96b6884b277555387288`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ab983521704a02527da2f58eca200e8b20069a8acf4d8b6b2619f0d0479c20d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `883dd0f9d951a62f0dbb8530c620950a0421b0355a223d1104a5cad497ebc05e`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b819ab7bd1f70cdc0fd98eed95a741e7cbb77d2b95ee8dbdca361883593ab102`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6e1dd6109c8b9a0ac0b54a538179868da057bd6ed0d407bb98599b3f8a66efe8`.
