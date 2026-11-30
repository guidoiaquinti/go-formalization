# Independent review of `math/big.decimal.round`

**Verdict: FAITHFUL**

The source selects the rounding direction after checking the cut bounds. The native and Lean control observes ties to even for both even and odd retained digits.

Pinned Go 1.27.0 and compiled Lean passed 61,232 rows on darwin/arm64, including 1,232 fixed cases and 20,000 sampled cases for each of seeds 17, 2718 and 65537. The independent control passed four literal rows and rejected eight mutated field expectations. The scoped kernel audit passed the registered property. The replay stays within the registered decimal windows and output sizes. [Independent control](../../../../difftest/math/big/decimal-round/review/main.go)

Run the control with `go run ./difftest/math/big/decimal-round/review`.

Evidence SHA-256: `8b8680777a7f7c6d7bfb4e505291d402b1b2ee32cf5dea1369836f19cd0200e1`

I checked the new Unix time helpers, type parameter views, runtime extrema, ZIP raw headers and compiler control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `7bc9d195abb43504e8fc28435a4abc55856b9dbe1e367b4c0e95dbc7f90e73b9`.

I checked the object IDs, ZIP file index and runtime string order additions and the compiler type control changes against this declaration’s evidence. Its scoped model, Go comparison and registered control are unchanged. The recorded results still apply. Previous digest `88bf6589d5a8136049e0035e6d5c7af8889ba2ca609f74f47f10a940973df216`.

I independently replayed 1,232 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed, and the scoped files match the isolated evidence. The previously documented input limits remain in effect. Previous digest `e554ea907dd88bf0cd9e9e13d17a4c62d97b6e19f6b9250c8474efc10d456aa6`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3ec13ccf198cb7704b5a15c78c9278e70149461a7aae30571bb2cc9775eaf004`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cb2736d3f3aab8adcf3050f1a9dffc4803d082554be03fb1bc541fae1a2676fa`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `27062744af1e38131e05781663cfd847db30d552ceebe15c69fa9dffdac60630`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5047490091aa0c8260c71cf7f87eefceb7ebe02ed92fda7fcc5f377b0aa268f4`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `fa837cf69c81d376fe8978bed7e883d47cec9cc7b69d080da268fd634c2614b2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f48fd2462071d7bfb58b6712debfc1bca50219d9a2cb81e485bdb91123ca08b9`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9f5386a8125d57684c97103105502d9d9ab08f04001005f0a5bae39601f0b303`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4cebe14c8cacb822a70043b61d58b259c076090d30669a861dbbd6b2988f35b7`.
