# Independent review of `math/big.nat.div`

**Verdict: FAITHFUL**

The source dispatches to single-word division before comparing magnitudes. A one-word exact quotient leaves existing remainder storage in place while returning an empty remainder. A smaller dividend with a multiword divisor leaves the quotient backing untouched. Independent controls cover both distinctions and both caller stack profiles.

Pinned Go 1.27.0 and compiled Lean passed 61,500 shared rows on darwin/arm64, including 54,904 direct large-path calls. Seeds were 17, 2718 and 65537. The independent control passed five literal rows including three direct large cases and rejected six altered expectations. The scoped kernel audit passed the registered properties. The claim covers ordinary normalized disjoint storage and nonzero divisors within the registered word limits. The model abstracts the internal quotient guesses and stack storage. [Independent control](../../../../difftest/math/big/nat-divide/review/main.go)

Run the control with `go run ./difftest/math/big/nat-divide/review`.

Evidence SHA-256: `18f21f09c9ccdbd2e9922e26c6028ff53195c1d6fcfc5c792f64797fae412917`

I independently replayed 1,500 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537 in an isolated worktree with pinned Go 1.27.0 darwin/arm64 and Lean 4.35.0. The registered control passed. The scoped Go driver, Lean model and controls match the reviewed evidence. The recorded native width and input limits still apply. Previous digest `87b5cccaf698a5e9b624ab65aed5c36b4f613500524da7059d57587b58368853`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `b76ff78bcb05e5550cda8bc5062621dc116140c0468ec6fd542593a96a72f4b8`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `3feaca64008d0650693dc5e0af1232ebf170043e64ead7d7c4861022c35f70ea`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `28daa7ea46006a70a000a84b605d90b6fdf4167163c82a13530bf98e5d8712f9`.
