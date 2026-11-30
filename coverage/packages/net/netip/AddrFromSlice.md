# Independent review of `net/netip.AddrFromSlice`

**Verdict: FAITHFUL**

Evidence SHA-256: `6696ea77e4948812fe14c278f0d59018e3dfeb8efc5a9c3780b8c6477b8f8239`

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `336a282b216668511ab5180f7de83a0e928c73c4a7585cd7d136ea9dd2192373`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `d00c79ef334e0c1871f34ba9d1a9479e44c161cbe1e81363d9cdc9343f4d454b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `ba2d8a0b9c2b24ce084d88d20c7d7f92311bf2c56fe3b6e890aee5fe3e8831c5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `325089789e391dcf5b26edba5b70bbd655d331daafbbefc75e23034ee59f3a0a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5c13b753d00c208745411ed186e38c669ba0948d1178b7d102b5517ff02f5189`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `4b41aaaff3de366a8f42000f9aad00bea42330a0b696ab37931377a2e559142a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `31aaa1af0ef70de49aed2c9fc06307c02b0de164c78f68ee4c95971cd49d1fd2`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80ad1afbf2cb4e8c28c53d9734b800131f90deb11eca91ea8a2f887e76e91a5d`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `761252f3158751c6947d18f38ad8f0815389ce2c3e052e58b6975535d1b080a1`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `9104ef5396bd3148314a8c8392575ab4b685511cafc3761626193acd3a375e55`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `a0c537443706dc146f451f99d395358eeccdca9e53c3ae60a05c19d6050e79d5`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `181751a7156dc1356725a254610f2e398e7e217c8e91cb00b44d502b3609e65a`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `c6827d91e809f653321b83b44202fe1e347d63a7c1bc0fbaca37c2024f2cef40`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `5e190e7018045156dbd12f15cf9539526a41742475b1c9b65d8860f836984f75`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `280cd194b0868b80949188b79fcfcf71612b2a1ee8db5a94e9d7ca97b66c1620`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `2cb535518acc38f8e96e832203d18d6297716d6af1dba102380db5a5b6d4b826`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `1029f66ac6afc6a5aa5b68138132be96326253b3be9a9de5d78c675bf360a97b`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `6c08afe86d198c3e0407d84c08319f80b7444f04e6bc30458b722b9fffe83983`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `974aca94106dc2b8a49cf921a9258e6a658e305785bf8ac374295a17b3562198`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cc099cd342ad05bdab7cfc3694ccc4cedb5006f0462e398ad1049cacdad77426`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `e1455360efd3be3a260f5dda34f2146b9b64a1ad6cde4f3e790486cbe92167ce`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `126c2d4d445fa20db9757186eab7474e4ad3411e365ba0fb6f889f81d2f8eb81`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `336d624c81078f6465f9f84dc262834f790031ae0da8c83fa525e047d002023c`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `80d6fe3f7a7f4ee20ec9adb3d61c1bb8bc1f25fb0f34a227467e31236d875b44`.

The review scope matched the preceding evidence, and the full comparison and control suite passed with Go 1.27.0 on darwin/arm64. Previous digest `cd4492d953bd1cdeb8d5a52499e8a0fee69cb5eb068d24bdc0a47a1a9a21630a`.

I compared the Lean model and native overlay with the pinned Go 1.27.0 declaration. Only four-byte and sixteen-byte inputs succeed. The sixteen-byte IPv4-mapped pattern remains an IPv6 address. The native comparison also checks that changing the input slice after construction does not affect the value.

I ran `go run ./difftest/net/netip/addr-fields/review` on darwin/arm64. Five independent literal rows matched pinned native Go and compiled Lean. The checks distinguish premature index rejection, unmapping a sixteen-byte address, retaining an IPv6 zone, and treating a valid all-zero IPv6 address as invalid. The author comparison passed 2,308 fixed cases and 60,000 sampled cases at seeds 17, 2718 and 65537. [Reviewer control](../../../../difftest/net/netip/addr-fields/review/main.go)

The domain contains reachable address states and sequential calls. The tests use raw byte zones and check the value returned by each operation.

## Independent re-review on 2026-11-28

Compared the pinned implementation, Lean theorem and differential oracle. The source accepts exactly four or sixteen bytes and sets family by the accepted length. Unmapping a sixteen-byte mapped input failed the control. The differential replay agreed on 2,308 fixed rows and 60,000 samples across seeds 17, 2718 and 65537 on Go 1.27.0 darwin/arm64 with Lean 4.35.0.

Previous evidence fingerprint `2467b1fc5f6fb898854bec4f18942a36c1e8f78a000a2d19bd0a82e5920e7104`.

Batch approval on 2026-11-28 carried this verdict forward after the shared differential-runner cleanup and a passing full verification run.
