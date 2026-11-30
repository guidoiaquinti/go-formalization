# Independent review of `math/big.nat.divLarge`

**Verdict: FAITHFUL**

The source scales the normalized divisor to a set top bit and uses a dividend window one word longer than the input. It normalizes the quotient and denormalizes the remainder in that window. The controls cover zero and nonzero scale shifts and an exact quotient at the 40-word recursive threshold, preserving the trailing spare cell beyond the extra word.

Pinned Go 1.27.0 and compiled Lean passed 61,500 shared rows on darwin/arm64, including 54,904 direct large-path calls. Seeds were 17, 2718 and 65537. The independent control passed five literal rows including three direct large cases and rejected six altered expectations. The scoped kernel audit passed the registered properties. The claim covers ordinary normalized disjoint storage and nonzero divisors within the registered word limits. The model abstracts the internal quotient guesses and stack storage. [Independent control](../../../../difftest/math/big/nat-divide/review/main.go)

Run the control with `go run ./difftest/math/big/nat-divide/review`.

Evidence SHA-256: `7042b35ab9ef0f10010db9d32fdeb4dd035b51b0d1d63401a72e2e5709676d77`

I independently replayed 1,500 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `c1b70b12324cc10c9f187174e2619c2c7a29ca7e59e7bf773c9189ea546618fc`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ed24c64540f9347a7a7bec17a1fe01802ee9bb3fd254381513cec66e2b47787d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e6d5d2ede222a8e1b184b0d910a35c55e649f72cbe6fba951e42f53a65947e4d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `f31e9db86947d68f464e645c9971c461dd098043dbcc7f3045a1db81994faaa0`.
